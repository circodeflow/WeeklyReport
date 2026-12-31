package model

import (
	"fmt"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"os"
	"path/filepath"
	"time"
)

type User struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	Username   string    `json:"username" gorm:"uniqueIndex;not null"`
	Password   string    `json:"-" gorm:"not null"`
	Name       string    `json:"name"`
	Department string    `json:"department"`
	Role       string    `json:"role" gorm:"index;not null"`
	CreatedAt  time.Time `json:"created_at"`
}
type Session struct {
	Token     string `gorm:"primaryKey"`
	UserID    uint   `gorm:"index"`
	CSRF      string
	ExpiresAt time.Time `gorm:"index"`
}
type Report struct {
	Tables      *Tables   `json:"tables,omitempty" gorm:"serializer:json"`
	ID          uint      `json:"id" gorm:"primaryKey"`
	UserID      uint      `json:"user_id" gorm:"uniqueIndex:person_week;index"`
	Name        string    `json:"name"`
	Department  string    `json:"department"`
	Year        int       `json:"year" gorm:"index"`
	Week        int       `json:"week"`
	WeekStart   string    `json:"week_start" gorm:"uniqueIndex:person_week;index"`
	WeekEnd     string    `json:"week_end"`
	Progress    string    `json:"progress"`
	NextPlan    string    `json:"next_plan"`
	SubmittedAt time.Time `json:"submitted_at"`
}
type Setting struct {
	Key   string `gorm:"primaryKey"`
	Value string
}
type ExportJob struct {
	ScheduleID uint    `json:"schedule_id" gorm:"index"`
	Trigger    string  `json:"trigger"`
	Slot       *string `json:"-" gorm:"uniqueIndex"`
	Snapshot   string  `json:"-"`
	Attempt    int     `json:"attempt"`
	Due        int64   `json:"due"`
	Version    int     `json:"version"`

	ID        string    `json:"id" gorm:"primaryKey"`
	UserID    uint      `json:"user_id"`
	Status    string    `json:"status"`
	Progress  int       `json:"progress"`
	Count     int       `json:"count"`
	Filter    string    `json:"filter"`
	Path      string    `json:"path"`
	Error     string    `json:"error"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
type AuditLog struct {
	ID        uint `gorm:"primaryKey"`
	UserID    uint
	Action    string
	Detail    string
	CreatedAt time.Time
}

func Open(path string) (*gorm.DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	db, err := gorm.Open(sqlite.Open(path+"?_journal_mode=WAL&_busy_timeout=10000&_foreign_keys=on&_txlock=immediate"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent), TranslateError: true})
	if err != nil {
		return nil, err
	}
	sql, err := db.DB()
	if err != nil {
		return nil, err
	}
	sql.SetMaxOpenConns(1)
	if err = db.AutoMigrate(&ReportTemplate{}, &User{}, &Session{}, &Report{}, &Setting{}, &ExportJob{}, &ExportSchedule{}, &AuditLog{}, &Department{}); err != nil {
		return nil, fmt.Errorf("初始化数据库失败: %w", err)
	}
	if err = migrateDepartments(db); err != nil {
		return nil, err
	}
	db.Model(&ExportJob{}).Where("status IN ?", []string{"queued", "running"}).Updates(map[string]any{"status": "failed", "error": "服务重启，请重新导出"})
	return db, nil
}
