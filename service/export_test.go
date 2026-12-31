package service

import (
	"encoding/json"
	"github.com/circodeflow/WeeklyReport/common"
	"github.com/circodeflow/WeeklyReport/model"
	"github.com/xuri/excelize/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBundleAndManifest(t *testing.T) {
	dir := t.TempDir()
	users := []model.User{{ID: 1, Name: "张三", Department: "研发", CreatedAt: time.Date(2020, 1, 1, 0, 0, 0, 0, common.Location)}, {ID: 2, Name: "李四", CreatedAt: time.Date(2020, 1, 1, 0, 0, 0, 0, common.Location)}}
	rows := []model.Report{{ID: 123, UserID: 1, Name: "张三", Department: "研发", Year: 2020, Week: 53, WeekStart: "2020-12-28", WeekEnd: "2021-01-03", Progress: "=HYPERLINK(\"https://example.org\")", NextPlan: "## 下周\n- 完成测试", SubmittedAt: time.Now()}}
	filter := Filter{Kind: "all_week", Start: "2020-12-28", End: "2020-12-28"}
	if err := BuildBundle(dir, "周报.xlsx", "batch-test", filter, users, rows); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "reports.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	var record map[string]any
	if err = json.Unmarshal(b, &record); err != nil {
		t.Fatal(err)
	}
	if record["schema_version"] != float64(1) || record["progress"] != rows[0].Progress || record["next_plan"] != rows[0].NextPlan {
		t.Fatal(record)
	}
	b, _ = os.ReadFile(filepath.Join(dir, "manifest.json"))
	var m struct {
		Records int
		Files   []struct {
			Name   string
			SHA256 string `json:"sha256"`
		}
	}
	json.Unmarshal(b, &m)
	if m.Records != 1 || len(m.Files) != 2 {
		t.Fatal(string(b))
	}
	for _, f := range m.Files {
		content, e := os.ReadFile(filepath.Join(dir, f.Name))
		if e != nil || common.Hash(string(content)) != f.SHA256 {
			t.Fatal("checksum mismatch", f.Name)
		}
	}
	book, err := excelize.OpenFile(filepath.Join(dir, "周报.xlsx"))
	if err != nil {
		t.Fatal(err)
	}
	defer book.Close()
	if len(book.GetSheetList()) != 3 {
		t.Fatal("missing sheets")
	}
	formula, _ := book.GetCellFormula("周报明细", "I2")
	if formula != "" {
		t.Fatal("formula injection", formula)
	}
	value, _ := book.GetCellValue("周报明细", "I2")
	if value != rows[0].Progress {
		t.Fatal(value)
	}
	status, _ := book.GetRows("提交情况")
	if len(status) != 3 || status[1][6] != "已提交" || status[2][6] != "未提交" {
		t.Fatal(status)
	}
}
func TestTemplatesAndValidation(t *testing.T) {
	for _, invalid := range []string{"../escape.xlsx", "{unknown}.xlsx", "hello.csv", "{user.xlsx", "a:b.xlsx"} {
		if ValidateTemplate(invalid) == nil {
			t.Error("accepted", invalid)
		}
	}
	name := Filename("{user}-{weeky}.report.xlsx", Filter{Kind: "users_week", Start: "2020-12-28", End: "2020-12-28"}, []model.User{{Name: "张/三"}}, nil)
	if name != "张_三-2020-W53.report.xlsx" {
		t.Fatal(name)
	}
	for _, c := range []SMBConfig{{Port: 445, Path: "../a", Dialect: "3.1.1"}, {Port: 445, Path: "/a", Dialect: "3.1.1"}, {Port: 445, Path: "a", Dialect: "2.1"}} {
		if ValidateSMB(c) == nil {
			t.Fatal("unsafe SMB config accepted")
		}
	}
	if HasContent(" ** \n # ") {
		t.Fatal("empty markdown accepted")
	}
	if !HasContent("完成任务") {
		t.Fatal("valid text rejected")
	}
	if got := excelText(strings.Repeat("😀", 17000)); len([]rune(got)) > 16400 {
		t.Fatal("excel text not bounded")
	}
}

func TestExportFolder(t *testing.T) {
	for _, bad := range []string{"..", "../周报", "{missing}", "{user"} {
		if validateNameTemplate(bad) == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	f := Filter{Start: "2026-12-21", End: "2026-12-21"}
	users := []model.User{{Name: "张/三"}}
	for _, batch := range []string{"a1b2c3d4", "12345678"} {
		got := folderName("{user}-周报-{start}至{end}", f, users, batch)
		if got != "张_三-周报-2026-12-21至2026-12-27-"+batch {
			t.Fatal(got)
		}
	}
	users[0].Name = strings.Repeat("张", 100)
	if got := folderName("{user}", f, users, "12345678"); len(got) > 240 || !strings.HasSuffix(got, "-12345678") {
		t.Fatal(got)
	}
}
