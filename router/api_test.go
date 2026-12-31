package router_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/circodeflow/WeeklyReport/model"
	"github.com/circodeflow/WeeklyReport/router"
	"github.com/circodeflow/WeeklyReport/service"
)

func expect(t *testing.T, h http.Handler, c *client, method, path string, data any, status int, parts ...string) {
	t.Helper()
	w := request(t, h, c, method, "/api/"+path, data)
	if w.Code != status || !json.Valid(w.Body.Bytes()) {
		t.Fatalf("%s %s: got %d %s, want %d", method, path, w.Code, w.Body, status)
	}
	for _, part := range parts {
		if !strings.Contains(w.Body.String(), part) {
			t.Fatalf("%s: missing %q in %s", path, part, w.Body)
		}
	}
}

func TestAccountLifecycle(t *testing.T) {
	a, h := fixture(t)
	p := map[string]string{"username": "admin", "password": "test-pass-123", "name": "admin"}
	expect(t, h, nil, "GET", "setup/status", nil, 200, `"initialized":false`)
	expect(t, h, nil, "POST", "auth/register", p, 409, "初始化")
	expect(t, h, nil, "POST", "setup", true, 400)
	expect(t, h, nil, "POST", "setup", nil, 400)
	admin := account(t, h, "/api/setup", "admin")
	expect(t, h, nil, "GET", "setup/status", nil, 200, `"initialized":true`)
	expect(t, h, nil, "POST", "auth/register", p, 409, "用户名")
	expect(t, h, nil, "POST", "auth/login", false, 400)
	p["password"] = "invalid"
	expect(t, h, nil, "POST", "auth/login", p, 401)
	expect(t, h, nil, "GET", "auth/me", nil, 401)
	expect(t, h, &admin, "GET", "auth/me", nil, 200, admin.csrf)
	invalid := admin
	invalid.csrf = ""
	expect(t, h, &invalid, "POST", "auth/logout", nil, 403)
	expect(t, h, &admin, "POST", "auth/logout", nil, 200)
	expect(t, h, &admin, "GET", "auth/me", nil, 401)
	login := account(t, h, "/api/auth/login", "admin")
	if err := a.DB.Model(&model.Session{}).Where("user_id = ?", 1).Update("expires_at", time.Now().Add(-time.Hour)).Error; err != nil {
		t.Fatal(err)
	}
	expect(t, h, &login, "GET", "auth/me", nil, 401)
	for range 20 {
		request(t, h, nil, "POST", "/api/auth/login", false)
	}
	expect(t, h, nil, "POST", "auth/login", p, 429)
	expect(t, h, nil, "POST", "auth/register", p, 429)
}

func TestReportQueriesAndRoles(t *testing.T) {
	_, h := fixture(t)
	admin := account(t, h, "/api/setup", "root")
	member := account(t, h, "/api/auth/register", "reader")
	role := func(id, value string, status int) {
		expect(t, h, &admin, "PATCH", "admin/users/"+id+"/role", map[string]string{"role": value}, status)
	}
	role("1", "employee", 409)
	role("0", "admin", 400)
	role("99", "admin", 409)
	role("2", "unknown", 400)
	role("2", "admin", 200)
	expect(t, h, &member, "GET", "admin/users?search=root", nil, 200, "root")
	role("2", "employee", 200)
	expect(t, h, &member, "GET", "admin/users", nil, 403)
	expect(t, h, &member, "GET", "weeks/current", nil, 200, "start", "end")
	const start = "2024-12-30"
	expect(t, h, &member, "POST", "reports", false, 400)
	expect(t, h, &member, "POST", "reports", map[string]string{"week_start": start, "department": "研发", "progress": "发布", "next_plan": "验收"}, 201, `"year":2025`)
	expect(t, h, &admin, "GET", "reports/me?user_ids=2", nil, 200, "[]")
	expect(t, h, &admin, "GET", "admin/reports?year=2025&user_ids=1,2&department=研发&search=read", nil, 200, "发布")
	expect(t, h, &admin, "GET", "admin/reports/statistics?start="+start, nil, 200, `"submitted":1`, `"missing":0`)
	for _, path := range []string{"reports/me?year=no", "admin/reports?user_ids=0", "admin/reports/statistics?start=no", "report-template"} {
		expect(t, h, &admin, "GET", path, nil, 400)
	}
	tmpl := model.ReportTemplate{Mode: "markdown", Start: start, DepartmentID: 99}
	expect(t, h, &admin, "POST", "admin/report-templates", tmpl, 400)
	tmpl.DepartmentID = 1
	expect(t, h, &admin, "POST", "admin/report-templates", tmpl, 201)
	expect(t, h, &admin, "GET", "admin/report-templates", nil, 200, start)
	expect(t, h, &member, "GET", "report-template?start="+start, nil, 200, "markdown")
}

func TestAdminValidation(t *testing.T) {
	a, h := fixture(t)
	c := account(t, h, "/api/setup", "admin")
	for _, path := range []string{"departments", "report-templates", "smb/test", "exports", "exports/preview", "export-schedules", "export-schedules/preview"} {
		expect(t, h, &c, "POST", "admin/"+path, false, 400)
	}
	expect(t, h, &c, "PUT", "admin/settings", false, 400)
	for _, path := range []string{"departments", "report-templates", "smb/test", "exports", "exports/preview", "export-schedules/preview"} {
		expect(t, h, &c, "POST", "admin/"+path, nil, 400)
	}
	expect(t, h, &c, "DELETE", "admin/departments/0", nil, 400)
	expect(t, h, &c, "DELETE", "admin/departments/99", nil, 404)
	expect(t, h, &c, "PATCH", "admin/users/99/department", nil, 404)
	expect(t, h, &c, "PATCH", "admin/users/1/department", map[string]string{"name": "不存在"}, 409)
	expect(t, h, &c, "PUT", "admin/departments/1", map[string]string{"name": "历史部门"}, 409)
	expect(t, h, &c, "GET", "auth/me", nil, 200, "研发")
	expect(t, h, &c, "POST", "admin/exports/preview", service.Filter{Kind: "all_year", Year: 2025}, 200, `"reports":0`)
	expect(t, h, &c, "GET", "admin/exports/missing", nil, 404)
	job := model.ExportJob{ID: "batch-123", ScheduleID: 1, Status: "failed", CreatedAt: time.Date(2025, 1, 1, 16, 0, 0, 0, time.UTC).Local()}
	if err := a.DB.Create(&job).Error; err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"exports", "exports/batch-123", "export-schedules/1/history?day=2025-01-02&status=failed"} {
		expect(t, h, &c, "GET", "admin/"+path, nil, 200, job.ID)
	}
	const base = "admin/export-schedules/"
	expect(t, h, &c, "GET", base+"1/history?day=2025-01-01", nil, 200, "[]")
	expect(t, h, &c, "GET", base+"1/history?day=bad", nil, 400)
	expect(t, h, &c, "GET", base+"0/history", nil, 400)
	expect(t, h, &c, "DELETE", base+"99", nil, 404)
	rules := model.ExportRules{Name: "日报", Days: []int{1}, At: "12:00", Weeks: 1, Scope: "all", Format: "xlsx", Split: "merged"}
	expect(t, h, &c, "POST", "admin/export-schedules", rules, 200)
	expect(t, h, &c, "GET", "admin/export-schedules", nil, 200, "last", job.ID)
	expect(t, h, &c, "POST", base+"1/retry/missing", nil, 400)
	a.DataDir = t.TempDir() + "/missing"
	expect(t, h, &c, "GET", "admin/backup", nil, 500)
}

func TestStaticRoutesAndOrigins(t *testing.T) {
	a, h := fixture(t)
	if w := request(t, h, nil, "GET", "/", nil); !strings.Contains(w.Body.String(), "API is running") {
		t.Fatal(w.Body)
	}
	assets := fstest.MapFS{"index.html": {Data: []byte("home")}, "assets/app.js": {}, "style.css": {}, "logo.svg": {}}
	h = router.New(a, assets)
	for _, tc := range []struct {
		method, path string
		status       int
		mime         string
	}{
		{"GET", "/api/health", 200, "application/json"}, {"GET", "/api/missing", 404, "application/json"}, {"POST", "/", 405, ""},
		{"GET", "/", 200, "text/html"}, {"GET", "/reports", 200, "text/html"}, {"GET", "/assets/app.js", 200, "text/javascript"}, {"GET", "/style.css", 200, "text/css"}, {"GET", "/logo.svg", 200, "image/svg+xml"}, {"GET", "/assets/missing", 404, ""},
	} {
		w := request(t, h, nil, tc.method, tc.path, nil)
		if w.Code != tc.status || !strings.HasPrefix(w.Header().Get("Content-Type"), tc.mime) || w.Header().Get("X-Frame-Options") != "DENY" {
			t.Fatal(tc, w.Code, w.Header())
		}
	}
	delete(assets, "index.html")
	if w := request(t, h, nil, "GET", "/", nil); w.Code != 404 {
		t.Fatal(w.Code)
	}
	t.Setenv("CORS_ALLOWED_ORIGINS", "example.org")
	for origin, want := range map[string]int{"http://localhost:3000": 405, "http://localhost:4000": 405, "https://example.org": 405, "https://other.example": 403} {
		req := httptest.NewRequest("POST", "http://localhost:3000/", nil)
		req.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatal(origin, w.Code)
		}
	}
}

func TestUnavailableSettingsAndDeletedUser(t *testing.T) {
	a, h := fixture(t)
	admin := account(t, h, "/api/setup", "admin")
	user := account(t, h, "/api/auth/register", "staff")
	expect(t, h, nil, "GET", "departments", nil, 200, "研发")
	if err := a.DB.Create(&model.Setting{Key: "system", Value: "{"}).Error; err != nil {
		t.Fatal(err)
	}
	expect(t, h, &user, "GET", "browse/reports", nil, 500, "权限")
	expect(t, h, &user, "GET", "auth/me", nil, 500, "权限")
	expect(t, h, &admin, "GET", "admin/settings", nil, 500, "配置")
	if err := a.DB.Delete(&model.User{}, 2).Error; err != nil {
		t.Fatal(err)
	}
	expect(t, h, &user, "GET", "reports/me", nil, 401, "账号不存在")
}
