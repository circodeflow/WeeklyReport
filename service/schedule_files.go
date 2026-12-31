package service

import (
	"encoding/json"
	"fmt"
	"github.com/circodeflow/WeeklyReport/common"
	"github.com/circodeflow/WeeklyReport/model"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type scheduledBatch struct {
	Rules   model.ExportRules
	Users   []model.User
	Filter  Filter
	MaxID   uint
	Version int
	Stamp   time.Time
}

func (b scheduledBatch) render(t string, users []model.User) string {
	dept := "全部部门"
	if len(users) > 0 {
		dept = users[0].Department
		for _, u := range users {
			if u.Department != dept {
				dept = "多个部门"
				break
			}
		}
		if dept == "" {
			dept = "未分配部门"
		}
	}
	// Expand dynamic values once so employee names cannot inject placeholders.
	return placeholder.ReplaceAllStringFunc(t, func(k string) string {
		switch k {
		case "{task}":
			return b.Rules.Name
		case "{version}":
			return strconv.Itoa(b.Version)
		case "{date}":
			return b.Stamp.In(common.Location).Format("20060102")
		case "{time}":
			return b.Stamp.In(common.Location).Format("150405")
		case "{department}":
			return dept
		default:
			return renderName(k, b.Filter, users)
		}
	})
}
func (b scheduledBatch) destination(base, batch string) string {
	for _, part := range strings.Split(b.Rules.Directory, "/") {
		if part != "" {
			base = path.Join(base, safeName(b.render(part, b.Users), "", 200))
		}
	}
	return path.Join(base, safeName(b.render(b.Rules.Folder, b.Users), "", 231)+"-"+batch)
}

type outputGroup struct {
	users        []model.User
	rows         []model.Report
	excel, lines string
}

func (b scheduledBatch) groups(rows []model.Report) []*outputGroup {
	var groups []*outputGroup
	byKey := map[string]*outputGroup{}
	byID := map[uint]*outputGroup{}
	for _, u := range b.Users {
		k := ""
		switch b.Rules.Split {
		case "person":
			k = fmt.Sprint(u.ID)
		case "department":
			k = u.Department
		}
		g := byKey[k]
		if g == nil {
			g = &outputGroup{}
			byKey[k] = g
			groups = append(groups, g)
		}
		g.users = append(g.users, u)
		byID[u.ID] = g
	}
	for _, r := range rows {
		if g := byID[r.UserID]; g != nil {
			g.rows = append(g.rows, r)
		}
	}
	for i, g := range groups {
		stem := strings.TrimSuffix(b.render(b.Rules.Filename, g.users), ".xlsx")
		if b.Rules.Split != "merged" {
			label := b.render("{department}", g.users)
			if b.Rules.Split == "person" {
				label = g.users[0].Name
			}
			if !strings.Contains(stem, label) {
				stem = label + "-" + stem
			}
			stem = fmt.Sprintf("%04d-%s", i+1, stem)
		}
		stem = safeName(stem, "", 220)
		if b.Rules.Format != "jsonl" {
			g.excel = stem + ".xlsx"
		}
		if b.Rules.Format != "xlsx" {
			g.lines = stem + ".jsonl"
		}
	}
	return groups
}
func buildScheduled(dir string, j model.ExportJob, b scheduledBatch, rows []model.Report) ([]string, error) {
	var files []string
	for _, g := range b.groups(rows) {
		if len(g.rows) == 0 {
			continue
		}
		if err := writeGroup(dir, g.excel, g.lines, j.ID, b.Filter, g.users, g.rows); err != nil {
			return nil, err
		}
		for _, name := range []string{g.excel, g.lines} {
			if name != "" {
				files = append(files, name)
			}
		}
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("没有可导出的周报")
	}
	extra := map[string]any{"schedule_id": j.ScheduleID, "trigger": j.Trigger, "version": j.Version, "split": b.Rules.Split}
	err := writeManifest(dir, j.ID, b.Filter, b.Users, rows, files, extra)
	return append(files, "manifest.json"), err
}
func writeLines(dir, name string, rows []model.Report) error {
	file, err := os.OpenFile(filepath.Join(dir, name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(file)
	for _, r := range rows {
		if err = enc.Encode(struct {
			model.Report
			Version int `json:"schema_version"`
		}{r, 1}); err != nil {
			file.Close()
			return err
		}
	}
	return file.Close()
}
