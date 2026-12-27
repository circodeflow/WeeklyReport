package model

import (
	"errors"
	"gorm.io/gorm"
)

type Department struct {
	ID   uint   `json:"id"`
	Name string `json:"name" gorm:"uniqueIndex;not null"`
}

var ErrDepartment = errors.New("部门已变更，请重新选择或留空")

func CheckDepartment(tx *gorm.DB, name string) error {
	if name == "" {
		return nil
	}
	var count int64
	if err := tx.Model(&Department{}).Where("name = ?", name).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return ErrDepartment
	}
	return nil
}

// Import legacy free-text names once. Reopening must not undo a rename or deletion.
func migrateDepartments(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		var count int64
		if err := tx.Model(&Setting{}).Where("key = ?", "departments_v1").Count(&count).Error; err != nil {
			return err
		}
		if count != 0 {
			return nil
		}
		if err := tx.Exec(`INSERT OR IGNORE INTO departments(name)
    SELECT department FROM users WHERE department <> ''
    UNION SELECT department FROM reports WHERE department <> ''`).Error; err != nil {
			return err
		}
		return tx.Create(&Setting{Key: "departments_v1", Value: "1"}).Error
	})
}
