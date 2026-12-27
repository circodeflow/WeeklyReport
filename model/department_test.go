package model

import (
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"path/filepath"
	"testing"
)

func TestLegacyDepartmentImportRunsOnce(t *testing.T) {
	file := filepath.Join(t.TempDir(), "legacy.db")
	legacy, err := gorm.Open(sqlite.Open(file))
	if err != nil {
		t.Fatal(err)
	}
	if err = legacy.AutoMigrate(&User{}, &Report{}); err != nil {
		t.Fatal(err)
	}
	legacy.Create(&User{Department: "现部门"})
	legacy.Create(&Report{Department: "原部门"})
	sql, _ := legacy.DB()
	sql.Close()
	db, err := Open(file)
	if err != nil {
		t.Fatal(err)
	}
	var count int64
	db.Model(&Department{}).Count(&count)
	if count != 2 {
		t.Fatal(count)
	}
	db.Where("name = ?", "原部门").Delete(&Department{})
	sql, _ = db.DB()
	sql.Close()
	db, err = Open(file)
	if err != nil {
		t.Fatal(err)
	}
	sql, _ = db.DB()
	defer sql.Close()
	db.Model(&Department{}).Count(&count)
	if count != 1 {
		t.Fatal("deleted department reimported")
	}
}
