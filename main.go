package main

import (
	"context"
	"github.com/circodeflow/WeeklyReport/common"
	"github.com/circodeflow/WeeklyReport/model"
	"github.com/circodeflow/WeeklyReport/router"
	"github.com/circodeflow/WeeklyReport/service"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	if err := common.ConfigureLogging(os.Stderr, os.Getenv("LOG_LEVEL")); err != nil {
		return err
	}
	dir := os.Getenv("DATA_DIR")
	if dir == "" {
		dir = "./data"
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	db, err := model.Open(dir + "/weekly-report.db")
	if err != nil {
		return err
	}
	sqlDB, _ := db.DB()
	defer sqlDB.Close()
	app, err := service.New(db, dir)
	if err != nil {
		return err
	}
	defer app.ExportWG.Wait()
	stopSchedules := app.StartSchedules()
	defer stopSchedules()
	web := webAssets()
	address := os.Getenv("LISTEN_ADDR")
	if address == "" {
		address = ":3000"
	}
	server := &http.Server{Addr: address, Handler: router.New(app, web), ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 60 * time.Second, IdleTimeout: 90 * time.Second, MaxHeaderBytes: 1 << 20}
	result := make(chan error, 1)
	go func() {
		log.Printf("WeeklyReport listening on %s", address)
		result <- server.ListenAndServe()
	}()
	select {
	case err := <-result:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		return server.Shutdown(shutdown)
	}
}
