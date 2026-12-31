package model

import (
	"path/filepath"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestOpenFailures(t *testing.T) {
	file := filepath.Join(t.TempDir(), "legacy.db")
	db, err := gorm.Open(sqlite.Open(file))
	if err != nil {
		t.Fatal(err)
	}
	conn, _ := db.DB()
	defer conn.Close()
	if _, err = Open(filepath.Join(file, "child", "db")); err == nil {
		t.Fatal("invalid data directory accepted")
	}
	if _, err = Open(t.TempDir()); err == nil {
		t.Fatal("directory opened as database")
	}
	if err = db.AutoMigrate(&Setting{}); err != nil {
		t.Fatal(err)
	}
	if err = migrateDepartments(db); err == nil {
		t.Fatal("imported from missing legacy tables")
	}
	var count int64
	if err = db.Model(&Setting{}).Count(&count).Error; err != nil || count != 0 {
		t.Fatal("migration flag persisted", err)
	}
	if err = CheckDepartment(db, "研发"); err == nil || err == ErrDepartment {
		t.Fatal("missing table treated as missing department")
	}
}
