package model

import "time"

type ExportRules struct {
	Name        string `json:"name"`
	Enabled     bool   `json:"enabled"`
	Days        []int  `json:"days"`
	At          string `json:"at"`
	Weeks       int    `json:"weeks"`
	Previous    bool   `json:"previous"`
	Early       bool   `json:"early"`
	LateDays    int    `json:"late_days"`
	Delay       int    `json:"delay"`
	Scope       string `json:"scope"`
	Departments []uint `json:"departments"`
	People      []uint `json:"people"`
	Exclude     []uint `json:"exclude"`
	SkipAdmins  bool   `json:"skip_admins"`
	Format      string `json:"format"`
	Split       string `json:"split"`
	Directory   string `json:"directory"`
	Folder      string `json:"folder"`
	Filename    string `json:"filename"`
}
type ExportSchedule struct {
	ID        uint        `json:"id"`
	Owner     uint        `json:"-"`
	Rules     ExportRules `json:"rules" gorm:"serializer:json"`
	UpdatedAt time.Time   `json:"updated_at"`
}
