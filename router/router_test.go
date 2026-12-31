package router_test

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/circodeflow/WeeklyReport/common"
	"github.com/circodeflow/WeeklyReport/model"
	"github.com/circodeflow/WeeklyReport/router"
	"github.com/circodeflow/WeeklyReport/service"
	"github.com/gin-gonic/gin"
	_ "github.com/mattn/go-sqlite3"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

type client struct{ cookie, csrf string }

func fixture(t *testing.T) (*service.App, http.Handler) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	dir := t.TempDir()
	db, e := model.Open(filepath.Join(dir, "test.db"))
	if e != nil {
		t.Fatal(e)
	}
	a, e := service.New(db, dir)
	if e != nil {
		t.Fatal(e)
	}
	if err := db.Create(&[]model.Department{{Name: "研发"}, {Name: "历史部门"}}).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { a.ExportWG.Wait(); sql, _ := db.DB(); sql.Close() })
	return a, router.New(a, nil)
}
func request(t *testing.T, r http.Handler, cl *client, method, path string, data any) *httptest.ResponseRecorder {
	t.Helper()
	b, _ := json.Marshal(data)
	req := httptest.NewRequest(method, path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	if cl != nil {
		req.Header.Set("Cookie", cl.cookie)
		req.Header.Set("X-CSRF-Token", cl.csrf)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}
func account(t *testing.T, r http.Handler, path, name string) client {
	t.Helper()
	w := request(t, r, nil, "POST", path, map[string]string{"username": name, "password": "test-pass-123", "name": name, "department": "研发"})
	if w.Code != 200 {
		t.Fatalf("account %s: %d %s", name, w.Code, w.Body)
	}
	var b struct {
		CSRF string `json:"csrf_token"`
	}
	json.Unmarshal(w.Body.Bytes(), &b)
	return client{cookie: w.Result().Cookies()[0].Name + "=" + w.Result().Cookies()[0].Value, csrf: b.CSRF}
}
func TestInitializationRace(t *testing.T) {
	a, r := fixture(t)
	var wg sync.WaitGroup
	codes := make(chan int, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			w := request(t, r, nil, "POST", "/api/setup", map[string]string{"username": fmt.Sprintf("admin%d", n), "password": "test-pass-123", "name": "首任管理员"})
			codes <- w.Code
		}(i)
	}
	wg.Wait()
	close(codes)
	successes := 0
	for c := range codes {
		if c == 200 {
			successes++
		} else if c != 409 {
			t.Fatalf("unexpected status %d", c)
		}
	}
	var n int64
	a.DB.Model(&model.User{}).Count(&n)
	if successes != 1 || n != 1 {
		t.Fatalf("created %d admins; success count %d", n, successes)
	}
}
func TestPermissionsAndImmutableReports(t *testing.T) {
	a, r := fixture(t)
	admin := account(t, r, "/api/setup", "admin")
	employee := account(t, r, "/api/auth/register", "employee")
	if w := request(t, r, &employee, "GET", "/api/admin/users", nil); w.Code != 403 {
		t.Fatal(w.Code)
	}
	current := common.WeekOf(time.Now())
	payload := map[string]string{"week_start": current.Start, "department": "历史部门", "progress": "## 完成\n- 完成接口", "next_plan": "开发导出"}
	if w := request(t, r, &employee, "POST", "/api/reports", payload); w.Code != 201 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if w := request(t, r, &employee, "POST", "/api/reports", payload); w.Code != 409 {
		t.Fatalf("duplicate accepted: %d %s", w.Code, w.Body)
	}
	if w := request(t, r, &admin, "PUT", "/api/reports/1", payload); w.Code != 404 {
		t.Fatalf("mutable route exists: %d", w.Code)
	}
	if w := request(t, r, &admin, "GET", "/api/reports/me", nil); w.Body.String() != "[]" {
		t.Fatalf("other user report leaked %s", w.Body)
	}
	w := request(t, r, &admin, "GET", "/api/admin/reports/statistics?start="+current.Start, nil)
	var stats struct{ Total, Submitted, Missing int }
	json.Unmarshal(w.Body.Bytes(), &stats)
	if stats.Total != 2 || stats.Submitted != 1 || stats.Missing != 1 {
		t.Fatalf("statistics: %s", w.Body)
	}
	start, _ := time.Parse("2006-01-02", current.Start)
	payload["week_start"] = start.AddDate(0, 0, 7).Format("2006-01-02")
	if w := request(t, r, &employee, "POST", "/api/reports", payload); w.Code != 400 {
		t.Fatal("accepted future")
	}
	payload["week_start"] = start.AddDate(0, 0, -7).Format("2006-01-02")
	if w := request(t, r, &employee, "POST", "/api/reports", payload); w.Code != 201 {
		t.Fatal("backfill blocked", w.Body)
	}
	payload["week_start"] = start.AddDate(0, 0, -14).Format("2006-01-02")
	payload["progress"] = " ** \n"
	if w := request(t, r, &employee, "POST", "/api/reports", payload); w.Code != 400 {
		t.Fatal("empty accepted")
	}
	var u model.User
	a.DB.First(&u, "username = ?", "employee")
	a.DB.Model(&u).Updates(map[string]any{"name": "新姓名", "department": "新部门"})
	var report model.Report
	a.DB.First(&report, "user_id = ? AND week_start = ?", u.ID, current.Start)
	if report.Name != "employee" || report.Department != "历史部门" {
		t.Fatal("snapshot changed")
	}
	bad := employee
	bad.csrf = "wrong"
	if w := request(t, r, &bad, "POST", "/api/auth/logout", nil); w.Code != 403 {
		t.Fatal("csrf allowed")
	}
	if w := request(t, r, &admin, "PATCH", "/api/admin/users/1/role", map[string]string{"role": "employee"}); w.Code != 409 {
		t.Fatal("last admin downgraded")
	}
	if w := request(t, r, &admin, "PATCH", "/api/admin/users/2/role", map[string]string{"role": "admin"}); w.Code != 200 {
		t.Fatal(w.Body)
	}
	if w := request(t, r, &employee, "GET", "/api/admin/users", nil); w.Code != 200 {
		t.Fatal("promotion not effective")
	}
	if w := request(t, r, &admin, "PATCH", "/api/admin/users/2/role", map[string]string{"role": "employee"}); w.Code != 200 {
		t.Fatal(w.Body)
	}
	if w := request(t, r, &employee, "GET", "/api/admin/users", nil); w.Code != 403 {
		t.Fatal("demotion not effective")
	}
	if w := request(t, r, &employee, "POST", "/api/auth/logout", nil); w.Code != 200 {
		t.Fatal(w.Body)
	}
	if w := request(t, r, &employee, "GET", "/api/reports/me", nil); w.Code != 401 {
		t.Fatal("session still valid")
	}
}
func TestSettingsBackupAndOrigin(t *testing.T) {
	a, r := fixture(t)
	admin := account(t, r, "/api/setup", "admin")
	s, _ := a.Settings(false)
	s.SMB.Host = "nas.example"
	s.SMB.Share = "reports"
	s.SMB.Username = "writer"
	s.SMB.Password = "private-test-password"
	invalidSMB := s.SMB
	invalidSMB.Port = 0
	if w := request(t, r, &admin, "POST", "/api/admin/smb/test", invalidSMB); w.Code != 400 || !strings.Contains(w.Body.String(), "SMB端口") || strings.Contains(w.Body.String(), invalidSMB.Password) {
		t.Fatalf("SMB diagnostics missing or sensitive: %s", w.Body.String())
	}
	if w := request(t, r, &admin, "PUT", "/api/admin/settings", s); w.Code != 200 {
		t.Fatal(w.Body)
	}
	w := request(t, r, &admin, "GET", "/api/admin/settings", nil)
	if strings.Contains(w.Body.String(), "private-test-password") {
		t.Fatal("password exposed")
	}
	var stored model.Setting
	a.DB.First(&stored, "key = ?", "system")
	if strings.Contains(stored.Value, "private-test-password") {
		t.Fatal("password stored in plaintext")
	}
	saved, _ := a.Settings(true)
	if saved.SMB.Password != s.SMB.Password {
		t.Fatal("decryption failed")
	}
	s.SMB.Password = ""
	if err := a.SaveSettings(s); err != nil {
		t.Fatal(err)
	}
	saved, _ = a.Settings(true)
	if saved.SMB.Password != "private-test-password" {
		t.Fatal("empty update cleared password")
	}
	s.SMB.Path = ""
	if w := request(t, r, &admin, "PUT", "/api/admin/settings", s); w.Code != 200 {
		t.Fatal(w.Body)
	}
	saved, err := a.Settings(true)
	if err != nil || saved.SMB.Path != "" {
		t.Fatalf("share root path not preserved: path=%q err=%v", saved.SMB.Path, err)
	}
	s.SMB.Path = "../escape"
	if w := request(t, r, &admin, "PUT", "/api/admin/settings", s); w.Code != 400 {
		t.Fatal("unsafe path accepted")
	}
	w = request(t, r, &admin, "GET", "/api/admin/backup", nil)
	if w.Code != 200 {
		t.Fatal(w.Body)
	}
	backup := filepath.Join(t.TempDir(), "backup.sqlite")
	if err := os.WriteFile(backup, w.Body.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	db, e := sql.Open("sqlite3", backup)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	var integrity string
	db.QueryRow("PRAGMA integrity_check").Scan(&integrity)
	if integrity != "ok" {
		t.Fatal(integrity)
	}
	var n int
	db.QueryRow("SELECT count(*) FROM users").Scan(&n)
	if n != 1 {
		t.Fatal("backup missing user")
	}
	req := httptest.NewRequest("POST", "/api/auth/login", strings.NewReader("{}"))
	req.Header.Set("Origin", "https://evil.example")
	res := httptest.NewRecorder()
	r.ServeHTTP(res, req)
	if res.Code != 403 {
		t.Fatal("cross origin allowed")
	}
}

func TestSchedulePermissions(t *testing.T) {
	_, h := fixture(t)
	admin := account(t, h, "/api/setup", "admin")
	staff := account(t, h, "/api/auth/register", "staff")
	const base = "/api/admin/export-schedules"
	for _, path := range []string{"", "/preview", "/1/run", "/1/retry/test"} {
		if w := request(t, h, &staff, "POST", base+path, nil); w.Code != 403 {
			t.Fatal(path, w.Code)
		}
	}
	if w := request(t, h, &staff, "GET", base, nil); w.Code != 403 {
		t.Fatal(w.Code)
	}
	r := model.ExportRules{Name: "导出", Days: []int{1}, At: "10:00", Weeks: 1, Scope: "all", Format: "xlsx", Split: "merged"}
	for _, step := range []struct{ method, path string }{{"POST", "/preview"}, {"POST", ""}, {"PUT", "/1"}, {"GET", ""}, {"POST", "/1/run"}, {"GET", "/1/history"}, {"DELETE", "/1"}} {
		if w := request(t, h, &admin, step.method, base+step.path, r); w.Code != 200 {
			t.Fatal(step, w.Code, w.Body.String())
		}
	}
}
