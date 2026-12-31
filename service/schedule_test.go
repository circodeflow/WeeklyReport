package service

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/circodeflow/WeeklyReport/common"
	"github.com/circodeflow/WeeklyReport/model"
)

func scheduleFixture(t *testing.T) (*App, model.ExportSchedule, time.Time) {
	t.Helper()
	dir := t.TempDir()
	db, err := model.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	app, err := New(db, dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { app.ExportWG.Wait(); sql, _ := db.DB(); sql.Close() })
	now := time.Date(2030, 1, 4, 17, 30, 0, 0, common.Location)
	s := model.ExportSchedule{Owner: 1, UpdatedAt: now.Add(-time.Hour), Rules: model.ExportRules{Name: "归档", Enabled: true, Days: []int{5}, At: "18:00", Weeks: 1, Early: true, Scope: "department", Departments: []uint{1}, SkipAdmins: true, Exclude: []uint{4}, Format: "both", Split: "person", Directory: "{year}/{weekly}", Folder: "{task}-{version}", Filename: "{department}-{user}"}}
	users := []model.User{{ID: 1, Username: "admin", Role: "admin", Department: "研发"}, {ID: 2, Username: "a", Name: "同名", Department: "研发"}, {ID: 3, Username: "b", Name: "同名", Department: "研发"}, {ID: 4, Username: "c", Department: "研发"}, {ID: 5, Username: "d"}}
	for i := range users {
		users[i].CreatedAt = now.AddDate(-2, 0, 0)
	}
	for _, v := range []any{&model.Department{ID: 1, Name: "研发"}, &users, &s} {
		if err = db.Create(v).Error; err != nil {
			t.Fatal(err)
		}
	}
	return app, s, now
}
func TestScheduleEarlyRetry(t *testing.T) {
	app, s, now := scheduleFixture(t)
	add := func(uid uint, at time.Time) {
		if err := app.DB.Create(&model.Report{UserID: uid, Department: "另填部门", WeekStart: "2029-12-31", SubmittedAt: at}).Error; err != nil {
			t.Fatal(err)
		}
	}
	jobs := func(n int) []model.ExportJob {
		app.ExportWG.Wait()
		var all []model.ExportJob
		if err := app.DB.Order("version").Find(&all).Error; err != nil || len(all) != n {
			t.Fatalf("jobs=%d err=%v", len(all), err)
		}
		return all
	}
	add(2, now)
	p, err := app.PreviewSchedule(s.Rules, now)
	if err != nil || p.Expected != 2 || p.Count != 1 || len(p.Missing) != 1 || !strings.Contains(p.Path, "2030/2030-W01/归档-1") {
		t.Fatal(p, err)
	}
	app.Tick(now)
	jobs(0)
	add(3, now)
	app.Tick(now)
	j := jobs(1)[0]
	if j.Trigger != "early" || j.Status != "failed" || !strings.Contains(j.Error, "NAS") {
		t.Fatal(j)
	}
	if err := app.DB.Model(&j).UpdateColumn("updated_at", now).Error; err != nil {
		t.Fatal(err)
	}
	app.Tick(now.Add(time.Hour))
	j = jobs(1)[0]
	if j.Attempt != 1 {
		t.Fatal(j)
	}
	app.Tick(j.UpdatedAt.Add(time.Minute))
	jobs(1)
}
func TestLateAndRestartCatchup(t *testing.T) {
	a, s, now := scheduleFixture(t)
	s.Rules.LateDays = 7
	s.Rules.Delay = 5
	if err := a.DB.Model(&s).UpdateColumn("rules", mustRules(t, s.Rules)).Error; err != nil {
		t.Fatal(err)
	}
	now = now.Add(time.Hour)
	a.Tick(now)
	a.Tick(now)
	var j model.ExportJob
	if err := a.DB.First(&j).Error; err != nil || j.Status != "skipped" {
		t.Fatal(err, j)
	}
	if err := a.DB.Create(&model.Report{UserID: 2, WeekStart: "2029-12-31", SubmittedAt: now}).Error; err != nil {
		t.Fatal(err)
	}
	a.Tick(now.Add(time.Minute))
	var n int64
	a.DB.Model(&model.ExportJob{}).Count(&n)
	if n != 1 {
		t.Fatal(n)
	}
	a.Tick(now.Add(6 * time.Minute))
	a.ExportWG.Wait()
	var late model.ExportJob
	if err := a.DB.First(&late, "version=2").Error; err != nil || late.Trigger != "late" || late.Count != 1 {
		t.Fatal(err, late)
	}
}
func mustRules(t *testing.T, r model.ExportRules) string {
	v, e := json.Marshal(r)
	if e != nil {
		t.Fatal(e)
	}
	return string(v)
}
func TestScheduledFiles(t *testing.T) {
	app, s, now := scheduleFixture(t)
	r := s.Rules
	r.Weeks = 3
	r.Early = false
	r.Previous = true
	b, p, e := app.prepare(r, now, now)
	if e != nil || p.Start != "2029-12-10" || p.End != "2029-12-24" {
		t.Fatal(p, e)
	}
	if len(b.Users) != 2 {
		t.Fatal(b.Users)
	}
	rows := []model.Report{{ID: 1, UserID: 2, WeekStart: p.Start}, {ID: 2, UserID: 3, WeekStart: p.Start}}
	for _, split := range []string{"merged", "department", "person"} {
		for _, format := range []string{"both", "jsonl", "xlsx"} {
			b.Rules.Format = format
			b.Rules.Split = split
			n := 1
			if split == "person" {
				n = 2
			}
			if format == "both" {
				n *= 2
			}
			dir := t.TempDir()
			files, err := buildScheduled(dir, model.ExportJob{ID: "test"}, b, rows)
			if err != nil || len(files) != n+1 || files[n] != "manifest.json" {
				t.Fatal(err, files)
			}
			for _, file := range files {
				if _, err = os.Stat(filepath.Join(dir, file)); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	for _, bad := range []string{"../secret", "/abs", "a//b", "{oops}", "a\\b"} {
		r.Directory = bad
		if ValidateRules(r) == nil {
			t.Fatal(bad)
		}
	}
}

func TestWeeklySlotsAndScope(t *testing.T) {
	a, s, now := scheduleFixture(t)
	r := s.Rules
	r.Days = []int{5, 7}
	prev, next := slots(r, now.UTC())
	if prev.Format("2006-01-02 15:04") != "2029-12-30 18:00" || next.Format("2006-01-02 15:04") != "2030-01-04 18:00" {
		t.Fatal(prev, next)
	}
	due, later := slots(r, next)
	if !due.Equal(next) || later.Sub(due) != 48*time.Hour {
		t.Fatal(due, later)
	}
	r.Scope = "people"
	r.People = []uint{1, 2, 4}
	b, p, err := a.prepare(r, due, now)
	if err != nil || p.Expected != 1 || len(b.Users) != 1 || b.Users[0].ID != 2 {
		t.Fatal(err, p, b.Users)
	}
	r.Exclude = []uint{2, 4}
	s.Rules = r
	if err = a.checkSlot(s, due, now); err != nil {
		t.Fatal(err)
	}
	var n int64
	if err = a.DB.Model(&model.ExportJob{}).Count(&n).Error; err != nil || n != 0 {
		t.Fatal(n, err)
	}
}

func TestScheduleConcurrentTick(t *testing.T) {
	a, _, now := scheduleFixture(t)
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Go(func() { a.Tick(now.Add(time.Hour)) })
	}
	wg.Wait()
	var n int64
	if err := a.DB.Model(&model.ExportJob{}).Count(&n).Error; err != nil || n != 1 {
		t.Fatal(n, err)
	}
}
