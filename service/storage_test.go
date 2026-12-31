package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/circodeflow/WeeklyReport/model"
)

// Use real files for the remote share so partial uploads and cleanup are observable.
type localShare struct {
	*os.Root
	fail   string
	closed bool
}

func (s *localShare) OpenFile(name string, flags int, mode os.FileMode) (io.WriteCloser, error) {
	if s.fail == "create" {
		return nil, os.ErrPermission
	}
	return s.Root.OpenFile(name, flags, mode)
}
func (s *localShare) ReadFile(name string) ([]byte, error) {
	if s.fail == "read" {
		return nil, os.ErrPermission
	}
	if s.fail == "corrupt" {
		return []byte("different"), nil
	}
	return s.Root.ReadFile(name)
}
func (s *localShare) Rename(old, new string) error {
	if s.fail == "rename" {
		return errors.New("rename failed: private-test-password")
	}
	return s.Root.Rename(old, new)
}

func withShare(t *testing.T, a *App, fail string) *localShare {
	t.Helper()
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { root.Close() })
	s := &localShare{Root: root, fail: fail}
	a.connect = func(_ context.Context, c SMBConfig) (remoteShare, error) {
		if c.Password != "private-test-password" {
			return remoteShare{}, errors.New("missing saved password")
		}
		return remoteShare{s, func() { s.closed = true }}, nil
	}
	return s
}

func configureShare(t *testing.T, a *App) SMBConfig {
	t.Helper()
	settings, err := a.Settings(false)
	if err != nil {
		t.Fatal(err)
	}
	settings.SMB.Host = "storage"
	settings.SMB.Share = "reports"
	settings.SMB.Username = "writer"
	settings.SMB.Password = "private-test-password"
	if err = a.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}
	settings.SMB.Password = ""
	return settings.SMB
}

func TestProbeCleanup(t *testing.T) {
	a, _, _ := scheduleFixture(t)
	c := configureShare(t, a)
	for _, stage := range []string{"", "create", "read", "corrupt"} {
		s := withShare(t, a, stage)
		err := a.TestSMB(c)
		if (err != nil) != (stage != "") || !s.closed {
			t.Fatalf("stage %q: %v closed=%v", stage, err, s.closed)
		}
		files, err := os.ReadDir(filepath.Join(s.Name(), c.Path))
		if err != nil || len(files) != 0 {
			t.Fatal(files, err)
		}
	}
}

func TestExportLifecycle(t *testing.T) {
	a, _, _ := scheduleFixture(t)
	f := Filter{Kind: "users_week", Start: "2024-12-30", UserIDs: []uint{2}, Search: "同名", Department: "原部门"}
	reject := func(msg string) {
		t.Helper()
		if _, err := a.QueueExport(1, f); err == nil || !strings.Contains(err.Error(), msg) {
			t.Fatalf("expected %s, got %v", msg, err)
		}
	}
	reject("没有")
	if err := a.DB.Create(&model.Report{UserID: 2, Department: f.Department, Name: "同名", WeekStart: f.Start, WeekEnd: "2025-01-05", Progress: "已完成"}).Error; err != nil {
		t.Fatal(err)
	}
	reject("NAS")
	c := configureShare(t, a)
	p, err := a.Preview(f)
	if err != nil || p.Users != 1 || p.Reports != 1 || p.Filter.End != f.Start || !strings.Contains(p.Filename, "2025-W01") {
		t.Fatal(p, err)
	}
	for _, stage := range []string{"", "create", "rename"} {
		s := withShare(t, a, stage)
		j, err := a.QueueExport(1, f)
		if err != nil {
			t.Fatal(err)
		}
		a.ExportWG.Wait()
		if err = a.DB.First(&j, "id=?", j.ID).Error; err != nil {
			t.Fatal(err)
		}
		if !s.closed || !strings.HasPrefix(j.Path, c.Share+"/") {
			t.Fatal(j)
		}
		if stage != "" {
			if j.Status != "failed" || j.Error == "" || strings.Contains(j.Error, "private-test-password") {
				t.Fatal(j)
			}
			continue
		}
		if j.Status != "completed" || j.Progress != 100 || j.Count != 1 {
			t.Fatal(j)
		}
		for _, name := range []string{p.Filename, "reports.jsonl", "manifest.json"} {
			dest := filepath.Join(strings.TrimPrefix(j.Path, c.Share+"/"), name)
			if b, err := s.ReadFile(dest); err != nil || len(b) == 0 {
				t.Fatal(dest, err)
			}
			if _, err := s.Stat(dest + ".part"); !os.IsNotExist(err) {
				t.Fatal("unfinished upload", dest)
			}
		}
	}
	for i := range 10 {
		if err = a.DB.Create(&model.ExportJob{ID: fmt.Sprint(i), Status: "queued"}).Error; err != nil {
			t.Fatal(err)
		}
	}
	reject("队列已满")
}

func TestFilterBoundaries(t *testing.T) {
	a, _, _ := scheduleFixture(t)
	const monday = "2024-12-30"
	for _, f := range []Filter{{Kind: "all_year", Year: 1969}, {Kind: "all_year"}, {Kind: "all_week"}, {Kind: "custom", Start: monday}, {Kind: "users_week", Start: monday}, {Kind: "users_year", Year: 2025, UserIDs: []uint{99}}, {Start: "invalid"}, {End: "invalid"}, {Start: monday, End: "2024-12-23"}, {UserIDs: make([]uint, 10001)}} {
		if _, err := a.NormalizeExport(f); err == nil {
			t.Fatalf("accepted invalid filter %s", f.Kind)
		}
	}
	f, err := a.NormalizeExport(Filter{Kind: "all_year", Year: 2025, Start: monday, UserIDs: []uint{2}})
	if err != nil || f.Start != "" || len(f.UserIDs) != 0 || renderName("{start}/{end}", f, nil) != "2024-12-30/2025-12-28" {
		t.Fatal(f, err)
	}
	f, err = a.NormalizeExport(Filter{Kind: "custom", Year: 2025, Start: monday, End: monday})
	if err != nil || f.Year != 0 || f.End != monday {
		t.Fatal(f, err)
	}
	if SafeFilename(" ... ") != "周报.xlsx" {
		t.Fatal("missing fallback")
	}
}

func TestSettingsRecovery(t *testing.T) {
	a, _, _ := scheduleFixture(t)
	configureShare(t, a)
	restarted, err := New(a.DB, a.DataDir)
	if err != nil {
		t.Fatal(err)
	}
	s, err := restarted.Settings(true)
	if err != nil || s.SMB.Password != "private-test-password" {
		t.Fatal("password not recovered", err)
	}
	for _, invalid := range []string{"!", "YQ=="} {
		if _, err = a.Decrypt(invalid); err == nil {
			t.Fatal("accepted corrupt setting")
		}
	}
	if err = os.WriteFile(filepath.Join(a.DataDir, "secret.key"), []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = New(a.DB, a.DataDir); err == nil {
		t.Fatal("invalid key accepted")
	}
	if err = a.DB.Model(&model.Setting{}).Where("key = ?", "system").Update("value", "{").Error; err != nil {
		t.Fatal(err)
	}
	if err = a.SaveSettings(s); err == nil {
		t.Fatal("overwrote invalid settings")
	}
}

func TestAttemptWindow(t *testing.T) {
	a := App{Attempts: map[string][]time.Time{}}
	for i := range 10001 {
		a.Attempts[fmt.Sprint(i)] = []time.Time{time.Now().Add(-time.Hour)}
	}
	for range 20 {
		if !a.AllowAttempt("client") {
			t.Fatal("early throttle")
		}
	}
	if a.AllowAttempt("client") || len(a.Attempts) != 1 {
		t.Fatal("limit or eviction failed")
	}
	a.Attempts["client"][0] = time.Now().Add(-16 * time.Minute)
	if !a.AllowAttempt("client") {
		t.Fatal("expired attempt counted")
	}
}

func TestInvalidRulesAndTemplates(t *testing.T) {
	a, s, _ := scheduleFixture(t)
	for _, change := range []func(*model.ExportRules){
		func(r *model.ExportRules) { r.At = "25:00" },
		func(r *model.ExportRules) { r.Weeks = 2; r.Early = true },
		func(r *model.ExportRules) { r.Departments = nil },
		func(r *model.ExportRules) { r.Format = "invalid" },
		func(r *model.ExportRules) { r.Directory = "../folder" },
	} {
		rules := s.Rules
		change(&rules)
		if ValidateRules(rules) == nil {
			t.Fatal("accepted", rules)
		}
	}
	for _, cols := range [][]model.Column{
		nil, {{Name: "", Type: "text"}}, {{Name: "a", Type: "invalid"}}, {{Name: "a", Type: "select"}}, {{Name: "a", Type: "select", Options: []string{"x", " x "}}},
	} {
		if ValidateReportTemplate(&model.ReportTemplate{Start: "2025-01-06", Mode: "table", Progress: cols, Plan: []model.Column{{Name: "task", Type: "text"}}}) == nil {
			t.Fatal("accepted", cols)
		}
	}
	for _, key := range []string{"folder", "custom"} {
		settings, err := a.Settings(false)
		if err != nil {
			t.Fatal(err)
		}
		settings.Templates[key] = "../bad"
		if err = a.SaveSettings(settings); err == nil {
			t.Fatal("accepted invalid template", key)
		}
	}
}
