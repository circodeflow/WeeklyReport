package router_test

import (
	"encoding/json"
	"testing"

	"github.com/circodeflow/WeeklyReport/common"
	"github.com/circodeflow/WeeklyReport/model"
	"time"
)

func TestMemberReportVisibility(t *testing.T) {
	a, r := fixture(t)
	admin := account(t, r, "/api/setup", "admin")
	member := account(t, r, "/api/auth/register", "member")
	other := account(t, r, "/api/auth/register", "other")
	week := common.WeekOf(time.Now())
	// A report from another member must be returned when visibility is enabled.
	payload := map[string]string{"week_start": week.Start, "department": "研发", "progress": "共享进展", "next_plan": "后续计划"}
	if w := request(t, r, &other, "POST", "/api/reports", payload); w.Code != 201 {
		t.Fatalf("submit: %d %s", w.Code, w.Body.String())
	}
	paths := []string{"/api/browse/users", "/api/browse/reports", "/api/browse/reports/statistics?start=" + week.Start}
	check := func(cl *client, path string, status int) {
		t.Helper()
		if w := request(t, r, cl, "GET", path, nil); w.Code != status {
			t.Fatalf("%s: got %d, want %d: %s", path, w.Code, status, w.Body.String())
		}
	}
	for _, path := range paths {
		check(nil, path, 401)
		check(&member, path, 403)
		check(&admin, path, 200)
	}
	settings, err := a.Settings(false)
	if err != nil {
		t.Fatal(err)
	}
	if settings.ReportsVisibleToMembers {
		t.Fatal("visibility should default to false")
	}
	settings.ReportsVisibleToMembers = true
	if w := request(t, r, &member, "PUT", "/api/admin/settings", settings); w.Code != 403 {
		t.Fatalf("member can change settings: %d", w.Code)
	}
	for _, visible := range []bool{true, false} {
		settings.ReportsVisibleToMembers = visible
		if w := request(t, r, &admin, "PUT", "/api/admin/settings", settings); w.Code != 200 {
			t.Fatalf("save: %d %s", w.Code, w.Body.String())
		}
		saved, err := a.Settings(false)
		if err != nil || saved.ReportsVisibleToMembers != visible {
			t.Fatalf("setting not persisted: %v", err)
		}
		var session struct {
			CanBrowse bool `json:"can_browse_reports"`
		}
		w := request(t, r, &member, "GET", "/api/auth/me", nil)
		if err := json.Unmarshal(w.Body.Bytes(), &session); err != nil || session.CanBrowse != visible {
			t.Fatalf("session permission: %s", w.Body.String())
		}
		status := 403
		if visible {
			status = 200
		}
		for _, path := range paths {
			check(&member, path, status)
		}
		if visible {
			var reports []model.Report
			w := request(t, r, &member, "GET", "/api/browse/reports", nil)
			if err := json.Unmarshal(w.Body.Bytes(), &reports); err != nil || len(reports) != 1 || reports[0].Progress != "共享进展" {
				t.Fatalf("shared report missing: %s", w.Body.String())
			}
			for _, path := range []string{"/api/admin/users", "/api/admin/settings", "/api/admin/exports", "/api/admin/backup"} {
				check(&member, path, 403)
			}
			for _, path := range []string{"/api/admin/exports", "/api/admin/exports/preview"} {
				if w := request(t, r, &member, "POST", path, map[string]string{"kind": "all_year"}); w.Code != 403 {
					t.Fatalf("member can export: %d", w.Code)
				}
			}
		}
		check(&member, "/api/reports/me", 200)
		check(&admin, "/api/browse/reports", 200)
	}
}
