package router_test

import (
	"github.com/circodeflow/WeeklyReport/common"
	"github.com/circodeflow/WeeklyReport/model"
	"testing"
	"time"
)

func TestDepartmentLifecycle(t *testing.T) {
	a, r := fixture(t)
	admin := account(t, r, "/api/setup", "manager")
	staff := account(t, r, "/api/auth/register", "staff")
	check := func(who *client, method, path string, body any, status int) {
		t.Helper()
		w := request(t, r, who, method, path, body)
		if w.Code != status {
			t.Fatalf("%s %s: got %d %s", method, path, w.Code, w.Body)
		}
	}
	dept := map[string]string{"name": "产品"}
	check(&staff, "POST", "/api/admin/departments", dept, 403)
	check(&admin, "POST", "/api/admin/departments", dept, 200)
	check(&admin, "POST", "/api/admin/departments", dept, 409)
	check(&admin, "PATCH", "/api/admin/users/2/department", dept, 200)
	payload := map[string]string{"week_start": common.WeekOf(time.Now()).Start, "progress": "交付", "next_plan": "测试", "department": "不存在"}
	check(&staff, "POST", "/api/reports", payload, 400)
	payload["department"] = "产品"
	check(&staff, "POST", "/api/reports", payload, 201)
	check(&admin, "PUT", "/api/admin/departments/3", map[string]string{"name": "产品组"}, 200)
	var user model.User
	var report model.Report
	a.DB.First(&user, 2)
	a.DB.First(&report)
	if user.Department != "产品组" || report.Department != "产品" {
		t.Fatalf("user %v, report %v", user.Department, report.Department)
	}
	check(&admin, "DELETE", "/api/admin/departments/3", nil, 409)
	check(&admin, "PATCH", "/api/admin/users/2/department", map[string]string{"name": ""}, 200)
	check(&admin, "DELETE", "/api/admin/departments/3", nil, 200)
	check(nil, "POST", "/api/auth/register", map[string]string{"username": "newbie", "name": "新员工", "password": "employee-test", "department": "产品组"}, 400)
}
