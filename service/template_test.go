package service

import (
	"github.com/circodeflow/WeeklyReport/model"
	"github.com/xuri/excelize/v2"
	"path/filepath"
	"testing"
)

func TestTemplatePublication(t *testing.T) {
	dir := t.TempDir()
	db, err := model.Open(filepath.Join(dir, "report.db"))
	if err != nil {
		t.Fatal(err)
	}
	sql, _ := db.DB()
	defer sql.Close()
	app := App{DB: db}
	d := model.Department{Name: "测试组"}
	if err = db.Create(&d).Error; err != nil {
		t.Fatal(err)
	}
	u := model.User{ID: 1, Department: d.Name, Name: "张三"}
	const start = "2025-01-06"
	publish := func(scope uint, mode string) uint {
		v := model.ReportTemplate{DepartmentID: scope, Start: start, Mode: mode, Progress: []model.Column{{Name: "状态", Type: "select", Options: []string{"完成"}, Required: true}}, Plan: []model.Column{{Name: "任务", Type: "text"}}}
		if e := ValidateReportTemplate(&v); e != nil {
			t.Fatal(e)
		}
		if e := db.Create(&v).Error; e != nil {
			t.Fatal(e)
		}
		return v.ID
	}
	check := func(week string, want uint) {
		got, e := ActiveTemplate(db, u, week)
		if e != nil || got.ID != want {
			t.Fatalf("got %v %v want %d", got, e, want)
		}
	}
	global := publish(0, "table")
	check("2024-12-30", 0)
	check(start, global)
	id := publish(d.ID, "table")
	check(start, id)
	submit := func(version uint, value string) error {
		_, e := app.Submit(u, start, "", "", "", &model.Tables{TemplateID: version, Progress: [][]string{{value}}, Plan: [][]string{{"测试|复核"}}})
		return e
	}
	if submit(global, "完成") == nil || submit(id, "") == nil || submit(id, "未知") == nil {
		t.Fatal("accepted stale or invalid cells")
	}
	if e := submit(id, "完成"); e != nil {
		t.Fatal(e)
	}
	publish(d.ID, "markdown")
	check(start, 0)
	publish(d.ID, "inherit")
	check(start, global)
	rows, e := app.Reports(Filter{})
	if e != nil || len(rows) != 1 || rows[0].Tables == nil || rows[0].Tables.TemplateID != id {
		t.Fatal(rows, e)
	}
	if e = BuildBundle(dir, "test.xlsx", "test", Filter{Kind: "all_week", Start: start, End: start}, []model.User{u}, rows); e != nil {
		t.Fatal(e)
	}
	book, e := excelize.OpenFile(filepath.Join(dir, "test.xlsx"))
	if e != nil {
		t.Fatal(e)
	}
	defer book.Close()
	for cell, want := range map[string]string{"F1": "状态", "F2": "完成", "F3": "任务", "F4": "测试|复核"} {
		if got, e := book.GetCellValue("模板明细", cell); e != nil || got != want {
			t.Fatal(cell, got, e)
		}
	}
}
