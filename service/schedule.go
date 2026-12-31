package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/circodeflow/WeeklyReport/common"
	"github.com/circodeflow/WeeklyReport/model"
	"gorm.io/gorm"
	"log/slog"
	"slices"
	"strings"
	"time"
)

func ValidateRules(r model.ExportRules) error {
	if strings.TrimSpace(r.Name) == "" || len(r.Name) > 150 {
		return errors.New("请填写计划名称（最多 150 字节）")
	}
	if t, e := time.Parse("15:04", r.At); e != nil || t.Format("15:04") != r.At || len(r.Days) == 0 || slices.Min(r.Days) < 1 || slices.Max(r.Days) > 7 {
		return errors.New("请选择执行星期和时间")
	}
	if r.Weeks < 1 || r.Weeks > 104 || r.Early && r.Weeks != 1 || r.LateDays < 0 || r.LateDays > 90 || r.Delay < 0 || r.Delay > 1440 {
		return errors.New("请检查周数、提前执行及补交时间")
	}
	if !(r.Scope == "all" || r.Scope == "people" && len(r.People) > 0 || r.Scope == "department" && len(r.Departments) > 0) {
		return errors.New("请选择人员或部门")
	}
	if !slices.Contains([]string{"merged", "person", "department"}, r.Split) || !slices.Contains([]string{"both", "xlsx", "jsonl"}, r.Format) {
		return errors.New("请选择文件格式与拆分方式")
	}
	parts := []string{}
	if r.Directory != "" {
		parts = strings.Split(r.Directory, "/")
	}
	if r.Folder != "" {
		parts = append(parts, r.Folder)
	}
	if r.Filename != "" {
		parts = append(parts, strings.TrimSuffix(r.Filename, ".xlsx"))
	}
	for _, t := range parts {
		if err := validateNameTemplate(strings.NewReplacer("{task}", "a", "{version}", "1", "{time}", "0").Replace(t)); err != nil {
			return err
		}
	}
	return nil
}
func slots(r model.ExportRules, now time.Time) (prev, next time.Time) {
	now = now.In(common.Location)
	t, _ := time.Parse("15:04", r.At)
	for d := -7; d <= 7; d++ {
		v := time.Date(now.Year(), now.Month(), now.Day()+d, t.Hour(), t.Minute(), 0, 0, common.Location)
		if !slices.Contains(r.Days, (int(v.Weekday())+6)%7+1) {
			continue
		}
		if v.After(now) {
			next = v
			break
		}
		prev = v
	}
	return
}

type SchedulePreview struct {
	Next     time.Time `json:"next"`
	Start    string    `json:"start"`
	End      string    `json:"end"`
	Expected int       `json:"expected"`
	Count    int       `json:"count"`
	Missing  []string  `json:"missing"`
	Path     string    `json:"path"`
	Files    []string  `json:"files"`
}

// Preview and polling need only identifiers and dates, never the report body.
func (a *App) scheduleRows(f Filter) ([]model.Report, error) {
	var rows []model.Report
	err := a.DB.Select("id", "user_id", "week_start", "submitted_at").Where("user_id IN ? AND week_start BETWEEN ? AND ?", f.UserIDs, f.Start, f.End).Find(&rows).Error
	return rows, err
}

func (a *App) prepare(r model.ExportRules, due, now time.Time) (scheduledBatch, SchedulePreview, error) {
	b := scheduledBatch{Rules: r, Stamp: now, Version: 1}
	p := SchedulePreview{Next: due, Missing: []string{}}
	if err := ValidateRules(r); err != nil {
		return b, p, err
	}
	end := due
	if r.Previous {
		end = end.AddDate(0, 0, -7)
	}
	p.Start = common.WeekOf(end.AddDate(0, 0, -7*(r.Weeks-1))).Start
	p.End = common.WeekOf(end).Start
	b.Filter = Filter{Start: p.Start, End: p.End, Kind: "custom"}
	if r.Weeks == 1 {
		b.Filter.Kind = "users_week"
	}
	cfg, err := a.Settings(false)
	if err != nil {
		return b, p, err
	}
	if b.Rules.Filename == "" {
		b.Rules.Filename = cfg.Templates[b.Filter.Kind]
	}
	if b.Rules.Folder == "" {
		b.Rules.Folder = cfg.Templates["folder"]
	}
	q := a.DB.Omit("password").Order("id")
	if r.Scope == "people" {
		q = q.Where("id IN ?", r.People)
	}
	if r.Scope == "department" {
		q = q.Where("department IN (?)", a.DB.Model(&model.Department{}).Select("name").Where("id IN ?", r.Departments))
	}
	if r.SkipAdmins {
		q = q.Where("role <> ?", "admin")
	}
	if len(r.Exclude) > 0 {
		q = q.Where("id NOT IN ?", r.Exclude)
	}
	if err = q.Find(&b.Users).Error; err != nil {
		return b, p, err
	}
	for _, u := range b.Users {
		b.Filter.UserIDs = append(b.Filter.UserIDs, u.ID)
	}
	if len(b.Users) == 0 {
		return b, p, nil
	}
	rows, err := a.scheduleRows(b.Filter)
	if err != nil {
		return b, p, err
	}
	seen := map[uint]map[string]bool{}
	for _, row := range rows {
		if seen[row.UserID] == nil {
			seen[row.UserID] = map[string]bool{}
		}
		seen[row.UserID][row.WeekStart] = true
		b.MaxID = max(b.MaxID, row.ID)
	}
	p.Count = len(rows)
	start, _ := time.ParseInLocation("2006-01-02", p.Start, common.Location)
	for _, u := range b.Users {
		for i := 0; i < r.Weeks; i++ {
			w := start.AddDate(0, 0, 7*i)
			if seen[u.ID][w.Format("2006-01-02")] {
				p.Expected++
				continue
			}
			if !u.CreatedAt.Before(w.AddDate(0, 0, 7)) {
				continue
			}
			p.Expected++
			p.Missing = append(p.Missing, u.Name+" · "+w.Format("01-02"))
		}
	}
	p.Path = b.destination(cfg.SMB.Path, "<批次号>")
	for _, g := range b.groups(rows) {
		for _, file := range []string{g.excel, g.lines} {
			if file != "" {
				p.Files = append(p.Files, file)
			}
		}
	}
	return b, p, nil
}
func (a *App) PreviewSchedule(r model.ExportRules, now time.Time) (SchedulePreview, error) {
	_, next := slots(r, now)
	_, p, err := a.prepare(r, next, next)
	return p, err
}

// dispatch runs under ScheduleMu. Each scheduled time owns one slot per version.
// A retry reuses that slot and the immutable report cutoff saved at enqueue time.
func (a *App) dispatch(j model.ExportJob, retry bool) error {
	var f Filter
	if err := json.Unmarshal([]byte(j.Filter), &f); err != nil {
		return err
	}
	settings, err := a.Settings(true)
	if err != nil {
		return err
	}
	if j.Status != "skipped" {
		var n int64
		if err = a.DB.Model(&model.ExportJob{}).Where("status IN ?", []string{"queued", "running"}).Count(&n).Error; err != nil {
			return err
		}
		if n >= 10 {
			return errors.New("导出队列已满")
		}
	}
	if retry {
		j.Attempt++
		res := a.DB.Model(&j).Where("status = ?", "failed").Updates(map[string]any{"status": "queued", "attempt": j.Attempt, "error": "", "path": "", "progress": 0})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return errors.New("任务不可重试")
		}
	} else if err = a.DB.Create(&j).Error; err != nil {
		return err
	}
	a.Audit(j.UserID, "schedule."+j.Trigger, j.ID)
	if j.Status != "skipped" {
		a.ExportWG.Add(1)
		go func() { defer a.ExportWG.Done(); a.runExport(j, f, settings) }()
	}
	return nil
}
func (a *App) enqueue(s model.ExportSchedule, b scheduledBatch, due time.Time, trigger string, count int) error {
	slot := fmt.Sprintf("%d/%d/%d", s.ID, due.Unix(), b.Version)
	snap, _ := json.Marshal(b)
	filter, _ := json.Marshal(b.Filter)
	j := model.ExportJob{ID: time.Now().In(common.Location).Format("20060102-150405") + "-" + common.RandomToken()[:8], ScheduleID: s.ID, UserID: s.Owner, Trigger: trigger, Due: due.Unix(), Slot: &slot, Status: "queued", Filter: string(filter), Snapshot: string(snap), Count: count, Version: b.Version}
	if trigger == "manual" {
		j.Slot = nil
	}
	if count == 0 {
		j.Status = "skipped"
		j.Error = "暂无已提交周报"
	}
	return a.dispatch(j, false)
}
func (a *App) RunNow(s model.ExportSchedule) error {
	now := time.Now()
	b, p, err := a.prepare(s.Rules, now, now)
	if err != nil {
		return err
	}
	return a.enqueue(s, b, now, "manual", p.Count)
}
func (a *App) checkSlot(s model.ExportSchedule, due, now time.Time) error {
	if due.Before(s.UpdatedAt) {
		return nil
	}
	early := due.After(now)
	// Only advance the first run of a weekly cycle. Later weekdays remain scheduled.
	if early && (!s.Rules.Early || (int(due.Weekday())+6)%7+1 != slices.Min(s.Rules.Days) || common.WeekOf(due).Start != common.WeekOf(now).Start) {
		return nil
	}
	var n int64
	if err := a.DB.Model(&model.ExportJob{}).Where("slot = ?", fmt.Sprintf("%d/%d/1", s.ID, due.Unix())).Count(&n).Error; err != nil || n > 0 {
		return err
	}
	b, p, err := a.prepare(s.Rules, due, now)
	if err != nil {
		return err
	}
	trigger := "timed"
	if early {
		if p.Expected == 0 || len(p.Missing) > 0 {
			return nil
		}
		trigger = "early"
	}
	return a.enqueue(s, b, due, trigger, p.Count)
}

var delays = []time.Duration{5 * time.Minute, 15 * time.Minute, 30 * time.Minute}

func (a *App) followUp(s model.ExportSchedule, now time.Time) error {
	var jobs []model.ExportJob
	if err := a.DB.Where("schedule_id=? AND slot IS NOT NULL AND ((status='failed' AND attempt < ?) OR due >= ?)", s.ID, len(delays), now.AddDate(0, 0, -s.Rules.LateDays).Unix()).Order("version DESC").Find(&jobs).Error; err != nil {
		return err
	}
	seen := map[int64]bool{}
	for _, j := range jobs {
		if seen[j.Due] {
			continue
		}
		seen[j.Due] = true
		if j.Status == "failed" && j.Attempt < len(delays) && !now.Before(j.UpdatedAt.Add(delays[j.Attempt])) {
			if err := a.dispatch(j, true); err != nil {
				return err
			}
		}
		if s.Rules.LateDays == 0 || j.Status != "completed" && j.Status != "skipped" || j.Due > now.Unix() || time.Unix(j.Due, 0).Before(s.UpdatedAt) {
			continue
		}
		var b scheduledBatch
		if err := json.Unmarshal([]byte(j.Snapshot), &b); err != nil {
			return err
		}
		if len(b.Users) == 0 {
			continue
		}
		rows, err := a.scheduleRows(b.Filter)
		if err != nil {
			return err
		}
		last := b.MaxID
		var stamp time.Time
		for _, r := range rows {
			if r.ID > b.MaxID {
				last = max(last, r.ID)
				if r.SubmittedAt.After(stamp) {
					stamp = r.SubmittedAt
				}
			}
		}
		if last == b.MaxID || now.Before(stamp.Add(time.Duration(s.Rules.Delay)*time.Minute)) {
			continue
		}
		b.Version++
		b.MaxID = last
		b.Stamp = now
		if err = a.enqueue(s, b, time.Unix(j.Due, 0), "late", len(rows)); err != nil {
			return err
		}
	}
	return nil
}
func (a *App) Tick(now time.Time) {
	a.ScheduleMu.Lock()
	defer a.ScheduleMu.Unlock()
	var plans []model.ExportSchedule
	if err := a.DB.Find(&plans).Error; err != nil {
		slog.Error("读取导出计划失败", "error", err)
		return
	}
	for _, s := range plans {
		if !s.Rules.Enabled || ValidateRules(s.Rules) != nil {
			continue
		}
		prev, next := slots(s.Rules, now)
		for _, due := range []time.Time{prev, next} {
			if err := a.checkSlot(s, due, now); err != nil && !errors.Is(err, gorm.ErrDuplicatedKey) {
				slog.Error("调度失败", "schedule", s.ID, "error", err)
			}
		}
		if err := a.followUp(s, now); err != nil {
			slog.Error("导出跟进失败", "schedule", s.ID, "error", err)
		}
	}
}
func (a *App) StartSchedules() func() {
	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for {
			a.Tick(time.Now())
			select {
			case <-stop:
				return
			case <-a.Wake:
			case <-ticker.C:
			}
		}
	}()
	return func() { close(stop); <-done }
}

func (a *App) RetrySchedule(id uint, job string) error {
	var j model.ExportJob
	if a.DB.First(&j, "id=? AND schedule_id=? AND status='failed'", job, id).Error != nil {
		return errors.New("没有可重试的失败任务")
	}
	return a.dispatch(j, true)
}
