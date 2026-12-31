package main

import (
	"context"
	"embed"
	"github.com/circodeflow/WeeklyReport/common"
	"github.com/circodeflow/WeeklyReport/model"
	"github.com/circodeflow/WeeklyReport/router"
	"github.com/circodeflow/WeeklyReport/service"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

//go:embed all:web/dist
var assets embed.FS

func main() {
	if err := common.ConfigureLogging(os.Stderr, os.Getenv("LOG_LEVEL")); err != nil {
		log.Fatal(err)
	}
	dir := os.Getenv("DATA_DIR")
	if dir == "" {
		dir = "./data"
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		log.Fatal(err)
	}
	db, err := model.Open(dir + "/weekly-report.db")
	if err != nil {
		log.Fatal(err)
	}
	sqlDB, _ := db.DB()
	defer sqlDB.Close()
	app, err := service.New(db, dir)
	if err != nil {
		log.Fatal(err)
	}
	defer app.ExportWG.Wait()
	stopSchedules := app.StartSchedules()
	defer stopSchedules()
	web, _ := fs.Sub(assets, "web/dist")
	address := os.Getenv("LISTEN_ADDR")
	if address == "" {
		address = ":3000"
	}
	server := &http.Server{Addr: address, Handler: router.New(app, web), ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 60 * time.Second, IdleTimeout: 90 * time.Second, MaxHeaderBytes: 1 << 20}
	go func() {
		log.Printf("WeeklyReport listening on %s", address)
		if e := server.ListenAndServe(); e != nil && e != http.ErrServerClosed {
			log.Fatal(e)
		}
	}()
	done := make(chan os.Signal, 1)
	signal.Notify(done, syscall.SIGINT, syscall.SIGTERM)
	<-done
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err = server.Shutdown(ctx); err != nil {
		log.Print(err)
	}
}
