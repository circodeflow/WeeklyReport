package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/circodeflow/WeeklyReport/common"
	"github.com/circodeflow/WeeklyReport/model"
	"github.com/xuri/excelize/v2"
	"log/slog"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

var placeholder = regexp.MustCompile(`\{([^{}]+)\}`)
var placeholders = map[string]bool{"user": true, "department": true, "year": true, "week": true, "weekly": true, "weeky": true, "start": true, "end": true, "date": true, "count": true}
var templateKeys = []string{"all_year", "users_year", "all_week", "users_week", "custom"}

func ValidateTemplate(t string) error {
	if !strings.HasSuffix(t, ".xlsx") {
		return errors.New("文件名模板需以.xlsx结尾")
	}
	return validateNameTemplate(t)
}
func validateNameTemplate(t string) error {
	if strings.Trim(t, " .") == "" || len(t) > 240 || strings.ContainsAny(t, "/\\:*?\"<>|\x00\r\n") {
		return errors.New("名称不能为空、超过 240 字节或包含路径和非法字符")
	}
	for _, m := range placeholder.FindAllStringSubmatch(t, -1) {
		if !placeholders[m[1]] {
			return fmt.Errorf("未知占位符 {%s}", m[1])
		}
	}
	if strings.ContainsAny(placeholder.ReplaceAllString(t, ""), "{}") {
		return errors.New("占位符括号不匹配")
	}
	return nil
}
func ValidateSettings(s Settings) error {
	if err := ValidateSMB(s.SMB); err != nil {
		return err
	}
	if t, ok := s.Templates["folder"]; ok {
		if err := validateNameTemplate(t); err != nil {
			return fmt.Errorf("批次文件夹：%w", err)
		}
	}
	for _, key := range templateKeys {
		if err := ValidateTemplate(s.Templates[key]); err != nil {
			return fmt.Errorf("%s: %w", key, err)
		}
	}
	return nil
}
func (a *App) NormalizeExport(f Filter) (Filter, error) {
	if err := f.Validate(); err != nil {
		return f, err
	}
	switch f.Kind {
	case "all_year", "users_year":
		if f.Year == 0 {
			return f, errors.New("请选择年度")
		}
		f.Start = ""
		f.End = ""
	case "all_week", "users_week":
		if f.Start == "" {
			return f, errors.New("请选择周次")
		}
		f.Year = 0
		f.End = f.Start
	case "custom":
		f.Year = 0
		if f.Start == "" || f.End == "" {
			return f, errors.New("自定义导出需要开始周和结束周")
		}
	default:
		return f, errors.New("请选择导出维度")
	}
	if strings.HasPrefix(f.Kind, "all_") {
		f.UserIDs = nil
	}
	if strings.HasPrefix(f.Kind, "users_") && len(f.UserIDs) == 0 {
		return f, errors.New("请至少选择一位人员")
	}
	if len(f.UserIDs) > 0 {
		var n int64
		a.DB.Model(&model.User{}).Where("id IN ?", f.UserIDs).Count(&n)
		seen := map[uint]bool{}
		for _, id := range f.UserIDs {
			seen[id] = true
		}
		if int(n) != len(seen) {
			return f, errors.New("选中人员不存在")
		}
	}
	return f, nil
}
func (a *App) ExportUsers(f Filter) ([]model.User, error) {
	q := a.DB.Order("id")
	if len(f.UserIDs) > 0 {
		q = q.Where("id IN ?", f.UserIDs)
	}
	if f.Search != "" {
		q = q.Where("name LIKE ?", "%"+f.Search+"%")
	}
	// Department filters use report snapshots, so transferred employees remain in historical exports.
	if f.Department != "" {
		q = q.Where("id IN (?)", a.DB.Model(&model.Report{}).Select("user_id").Where("department = ?", f.Department))
	}
	var users []model.User
	err := q.Find(&users).Error
	return users, err
}
func SafeFilename(s string) string {
	return safeName(s, ".xlsx", 240)
}
func safeName(s, suffix string, limit int) string {
	s = strings.Map(func(r rune) rune {
		if r < 32 || strings.ContainsRune("/\\:*?\"<>|", r) {
			return '_'
		}
		return r
	}, s)
	s = strings.Trim(s, " .")
	if s == "" {
		s = "周报" + suffix
	}
	for len(s) > limit {
		base := strings.TrimSuffix(s, suffix)
		_, size := utf8.DecodeLastRuneInString(base)
		s = base[:len(base)-size] + suffix
	}
	return s
}
func Filename(t string, f Filter, users []model.User, rows []model.Report) string {
	return SafeFilename(renderName(t, f, users))
}
func folderName(t string, f Filter, users []model.User, batch string) string {
	return safeName(renderName(t, f, users), "", 231) + "-" + batch
}
func renderName(t string, f Filter, users []model.User) string {
	user := "全部人员"
	dept := "全部部门"
	if len(users) == 1 {
		user = users[0].Name
		dept = users[0].Department
	} else if len(f.UserIDs) > 0 {
		user = "选中" + strconv.Itoa(len(users)) + "人"
	}
	year := f.Year
	start, end := f.Start, f.End
	week := 0
	weekly := ""
	if start != "" {
		w, _ := common.ParseWeek(start)
		year = w.Year
		week = w.Number
		weekly = fmt.Sprintf("%d-W%02d", year, week)
	}
	if f.Year != 0 {
		start = isoStart(f.Year, 1).Format("2006-01-02")
		end = isoStart(f.Year+1, 1).AddDate(0, 0, -1).Format("2006-01-02")
	} else if end != "" {
		w, _ := common.ParseWeek(end)
		end = w.End
	}
	vals := map[string]string{"user": user, "department": dept, "year": strconv.Itoa(year), "week": fmt.Sprintf("%02d", week), "weekly": weekly, "weeky": weekly, "start": start, "end": end, "date": time.Now().In(common.Location).Format("20060102"), "count": strconv.Itoa(len(users))}
	return placeholder.ReplaceAllStringFunc(t, func(m string) string { return vals[strings.Trim(m, "{}")] })
}
func isoStart(y, w int) time.Time {
	t := time.Date(y, 1, 4, 0, 0, 0, 0, common.Location)
	return t.AddDate(0, 0, -(int(t.Weekday())+6)%7+(w-1)*7)
}

type ExportPreview struct {
	Filter   Filter `json:"filter"`
	Users    int    `json:"users"`
	Reports  int    `json:"reports"`
	Filename string `json:"filename"`
	Path     string `json:"path"`
	Folder   string `json:"folder"`
}

func (a *App) Preview(f Filter) (ExportPreview, error) {
	f, err := a.NormalizeExport(f)
	if err != nil {
		return ExportPreview{}, err
	}
	rows, err := a.Reports(f)
	if err != nil {
		return ExportPreview{}, err
	}
	users, err := a.ExportUsers(f)
	if err != nil {
		return ExportPreview{}, err
	}
	s, err := a.Settings(false)
	if err != nil {
		return ExportPreview{}, err
	}
	return ExportPreview{f, len(users), len(rows), Filename(s.Templates[f.Kind], f, users, rows), s.SMB.Path, folderName(s.Templates["folder"], f, users, "<批次号>")}, nil
}
func (a *App) QueueExport(uid uint, f Filter) (model.ExportJob, error) {
	preview, err := a.Preview(f)
	if err != nil {
		return model.ExportJob{}, err
	}
	if preview.Reports == 0 {
		return model.ExportJob{}, errors.New("所选范围没有已提交周报")
	}
	settings, err := a.Settings(true)
	if err != nil {
		return model.ExportJob{}, err
	}
	if settings.SMB.Host == "" || settings.SMB.Share == "" {
		return model.ExportJob{}, errors.New("请先在系统设置中配置NAS")
	}
	var active int64
	a.DB.Model(&model.ExportJob{}).Where("status IN ?", []string{"queued", "running"}).Count(&active)
	if active >= 10 {
		return model.ExportJob{}, errors.New("导出队列已满，请稍后重试")
	}
	b, _ := json.Marshal(preview.Filter)
	j := model.ExportJob{ID: time.Now().In(common.Location).Format("20060102-150405") + "-" + common.RandomToken()[:8], UserID: uid, Status: "queued", Filter: string(b), Count: preview.Reports}
	if err = a.DB.Create(&j).Error; err != nil {
		return j, err
	}
	a.Audit(uid, "export.create", j.ID)
	a.ExportWG.Add(1)
	go func() { defer a.ExportWG.Done(); a.runExport(j, preview.Filter, settings) }()
	return j, nil
}
func (a *App) runExport(j model.ExportJob, f Filter, s Settings) {
	a.ExportMu.Lock()
	defer a.ExportMu.Unlock()
	update := func(status string, p int, msg string) {
		msg = SMBError(s.SMB, errors.New(msg))
		if status == "failed" {
			slog.Error("导出失败", "job_id", j.ID, "progress", p, "error", msg)
		} else {
			slog.Debug("导出任务进度", "job_id", j.ID, "status", status, "progress", p)
		}
		a.DB.Model(&model.ExportJob{}).Where("id = ?", j.ID).Updates(map[string]any{"status": status, "progress": p, "error": msg})
	}
	defer func() {
		if r := recover(); r != nil {
			update("failed", 0, "导出发生异常，请重试")
		}
	}()
	update("running", 10, "")
	dir, err := os.MkdirTemp(a.DataDir, "export-")
	if err != nil {
		update("failed", 0, "无法创建临时目录："+err.Error())
		return
	}
	defer os.RemoveAll(dir)
	rows, err := a.Reports(f)
	if err != nil {
		update("failed", 0, "读取周报失败："+err.Error())
		return
	}
	var files []string
	var dest string
	batch := j.ID[len(j.ID)-8:]
	if j.Attempt > 0 {
		batch = common.RandomToken()[:8]
	}
	if j.ScheduleID != 0 {
		var b scheduledBatch
		if err = json.Unmarshal([]byte(j.Snapshot), &b); err == nil {
			rows = slices.DeleteFunc(rows, func(r model.Report) bool { return r.ID > b.MaxID })
			dest = b.destination(s.SMB.Path, batch)
			files, err = buildScheduled(dir, j, b, rows)
		}
	} else {
		users, e := a.ExportUsers(f)
		if e != nil {
			update("failed", 0, "读取人员失败："+e.Error())
			return
		}
		name := Filename(s.Templates[f.Kind], f, users, rows)
		dest = path.Join(s.SMB.Path, folderName(s.Templates["folder"], f, users, batch))
		files = []string{name, "reports.jsonl", "manifest.json"}
		err = BuildBundle(dir, name, j.ID, f, users, rows)
	}
	if err != nil {
		update("failed", 0, err.Error())
		return
	}
	if s.SMB.Host == "" || s.SMB.Share == "" {
		update("failed", 0, "请先配置 NAS")
		return
	}
	update("running", 50, "")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	remote, err := connectSMB(ctx, s.SMB)
	if err != nil {
		update("failed", 0, "SMB3连接失败："+SMBError(s.SMB, err))
		return
	}
	defer remote.Close()
	if parent := path.Dir(dest); parent != "." {
		err = remote.Share.MkdirAll(parent, 0750)
	}
	if err == nil {
		err = remote.Share.Mkdir(dest, 0750)
	}
	if err != nil {
		update("failed", 0, "NAS目录创建失败："+SMBError(s.SMB, err))
		return
	}
	a.DB.Model(&model.ExportJob{}).Where("id = ?", j.ID).Update("path", path.Join(s.SMB.Share, dest))
	for i, file := range files {
		slog.Debug("上传导出文件", "job_id", j.ID, "remote_path", path.Join(dest, file))
		if err = upload(remote.Share, filepath.Join(dir, file), path.Join(dest, file)); err != nil {
			update("failed", 0, "文件写入NAS失败："+SMBError(s.SMB, err))
			return
		}
		update("running", 50+45*(i+1)/len(files), "")
	}
	update("completed", 100, "")
}
func BuildBundle(dir, name, id string, f Filter, users []model.User, rows []model.Report) error {
	if err := writeGroup(dir, name, "reports.jsonl", id, f, users, rows); err != nil {
		return err
	}
	return writeManifest(dir, id, f, users, rows, []string{name, "reports.jsonl"}, nil)
}
func writeGroup(dir, name, lines, id string, f Filter, users []model.User, rows []model.Report) error {
	if lines != "" {
		if err := writeLines(dir, lines, rows); err != nil {
			return err
		}
	}
	if name == "" {
		return nil
	}
	var err error
	book := excelize.NewFile()
	defer book.Close()
	book.SetSheetName("Sheet1", "汇总")
	book.NewSheet("周报明细")
	book.NewSheet("提交情况")
	summary := [][]any{{"导出ID", id}, {"时区", "Asia/Shanghai"}, {"人员数量", len(users)}, {"周报数量", len(rows)}, {"ISO年度", f.Year}, {"开始周", f.Start}, {"结束周", f.End}, {"生成时间", time.Now().In(common.Location).Format(time.RFC3339)}}
	for i, row := range summary {
		cell, _ := excelize.CoordinatesToCellName(1, i+1)
		if err := book.SetSheetRow("汇总", cell, &row); err != nil {
			return err
		}
	}
	header := []any{"周报ID", "用户ID", "填写人", "所属部门", "ISO年度", "ISO周次", "周开始", "周结束", "本周进展", "下周计划", "提交时间"}
	book.SetSheetRow("周报明细", "A1", &header)
	tableRow := 1
	seen := map[string]bool{}
	for i, r := range rows {
		if r.Tables != nil {
			if tableRow == 1 {
				if _, err = book.NewSheet("模板明细"); err != nil {
					return err
				}
			}
			for j, grid := range [][][]string{r.Tables.Progress, r.Tables.Plan} {
				title := []string{"本周工作总结", "下周工作预计"}[j]
				for k, cells := range grid {
					line := []any{r.ID, r.Name, r.Department, r.WeekStart, title}
					if k == 0 {
						line = []any{"周报ID", "填写人", "所属部门", "周开始", "栏目"}
					}
					for _, v := range cells {
						line = append(line, excelText(v))
					}
					if err = book.SetSheetRow("模板明细", fmt.Sprintf("A%d", tableRow), &line); err != nil {
						return err
					}
					tableRow++
				}
			}
		}
		// Excel cells have a 32767 UTF-16 unit limit. JSONL always preserves complete Markdown.
		row := []any{r.ID, r.UserID, r.Name, r.Department, r.Year, r.Week, r.WeekStart, r.WeekEnd, excelText(r.Progress), excelText(r.NextPlan), r.SubmittedAt.In(common.Location).Format(time.RFC3339)}
		cell, _ := excelize.CoordinatesToCellName(1, i+2)
		if err = book.SetSheetRow("周报明细", cell, &row); err != nil {
			return err
		}
		seen[fmt.Sprintf("%d:%s", r.UserID, r.WeekStart)] = true
	}
	statusHeader := []any{"用户ID", "姓名", "部门", "ISO年度", "ISO周次", "周开始", "提交状态"}
	book.SetSheetRow("提交情况", "A1", &statusHeader)
	start, end := f.Start, f.End
	if f.Year != 0 {
		start = isoStart(f.Year, 1).Format("2006-01-02")
		end = isoStart(f.Year+1, 1).AddDate(0, 0, -7).Format("2006-01-02")
	}
	if end > common.WeekOf(time.Now()).Start {
		end = common.WeekOf(time.Now()).Start
	}
	t, _ := time.ParseInLocation("2006-01-02", start, common.Location)
	n := 2
	for ; t.Format("2006-01-02") <= end && !t.IsZero(); t = t.AddDate(0, 0, 7) {
		w := common.WeekOf(t)
		for _, u := range users {
			filled := seen[fmt.Sprintf("%d:%s", u.ID, w.Start)]
			if !filled && u.CreatedAt.After(t.AddDate(0, 0, 7)) {
				continue
			}
			status := "未提交"
			if filled {
				status = "已提交"
			}
			row := []any{u.ID, u.Name, u.Department, w.Year, w.Number, w.Start, status}
			cell, _ := excelize.CoordinatesToCellName(1, n)
			book.SetSheetRow("提交情况", cell, &row)
			n++
		}
	}
	style, _ := book.NewStyle(&excelize.Style{Alignment: &excelize.Alignment{Vertical: "top", WrapText: true}})
	for _, sheet := range []string{"周报明细", "提交情况"} {
		last := len(rows) + 1
		endCol := "K"
		if sheet == "提交情况" {
			last = n - 1
			endCol = "G"
		}
		book.SetPanes(sheet, &excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"})
		book.AutoFilter(sheet, fmt.Sprintf("A1:%s%d", endCol, max(last, 1)), nil)
		book.SetColWidth(sheet, "A", endCol, 18)
		book.SetCellStyle(sheet, "A1", fmt.Sprintf("%s%d", endCol, max(last, 1)), style)
	}
	book.SetColWidth("汇总", "A", "B", 30)
	book.SetColWidth("周报明细", "I", "J", 65)
	if err = book.SaveAs(filepath.Join(dir, name)); err != nil {
		return err
	}
	return nil
}
func writeManifest(dir, id string, f Filter, users []model.User, rows []model.Report, names []string, extra map[string]any) error {
	manifest := map[string]any{"schema_version": 1, "export_id": id, "generated_at": time.Now().In(common.Location).Format(time.RFC3339), "timezone": "Asia/Shanghai", "filter": f, "users": len(users), "records": len(rows), "deduplication_key": []string{"user_id", "week_start"}}
	files := []map[string]any{}
	for k, v := range extra {
		manifest[k] = v
	}
	for _, filename := range names {
		b, e := os.ReadFile(filepath.Join(dir, filename))
		if e != nil {
			return e
		}
		files = append(files, map[string]any{"name": filename, "bytes": len(b), "sha256": common.Hash(string(b))})
	}
	manifest["files"] = files
	b, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "manifest.json"), b, 0600)
}
func excelText(s string) string {
	count := 0
	var b strings.Builder
	for _, r := range s {
		n := 1
		if r > 0xFFFF {
			n = 2
		}
		if count+n > 32700 {
			b.WriteString("\n[完整正文见 reports.jsonl]")
			break
		}
		b.WriteRune(r)
		count += n
	}
	return b.String()
}
