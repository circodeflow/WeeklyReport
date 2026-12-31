package service

import (
	"errors"
	"github.com/circodeflow/WeeklyReport/common"
	"github.com/circodeflow/WeeklyReport/model"
	"gorm.io/gorm"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

var markdownNoise = regexp.MustCompile("[\\s#*_~`>\\[\\]()!|+\\-]+")

func HasContent(s string) bool { return markdownNoise.ReplaceAllString(strings.TrimSpace(s), "") != "" }
func (a *App) Submit(u model.User, start, department, progress, plan string, tables *model.Tables) (model.Report, error) {
	w, err := common.ParseWeek(start)
	if err != nil {
		return model.Report{}, err
	}
	if w.Start > common.WeekOf(time.Now()).Start {
		return model.Report{}, errors.New("不能填写未来周报")
	}
	var r model.Report
	err = a.DB.Transaction(func(tx *gorm.DB) error {
		t, e := ActiveTemplate(tx, u, start)
		if e != nil {
			return e
		}
		if t.Mode == "table" {
			if tables == nil || tables.TemplateID != t.ID {
				return errors.New("模板已更新，请刷新后填写")
			}
			progress, e = renderRows(t.Progress, &tables.Progress)
			if e != nil {
				return e
			}
			plan, e = renderRows(t.Plan, &tables.Plan)
			if e != nil {
				return e
			}
		} else if tables != nil {
			return errors.New("模板已更新，请刷新后填写")
		}
		if !HasContent(progress) || !HasContent(plan) {
			return errors.New("本周进展和下周计划均为必填")
		}
		if len(progress) > 60000 || len(plan) > 60000 || utf8.RuneCountInString(department) > 100 {
			return errors.New("正文不能超过60000字节，部门不能超过100字")
		}
		r = model.Report{Tables: tables, UserID: u.ID, Name: u.Name, Department: strings.TrimSpace(department), Year: w.Year, Week: w.Number, WeekStart: w.Start, WeekEnd: w.End, Progress: strings.TrimSpace(progress), NextPlan: strings.TrimSpace(plan), SubmittedAt: time.Now().In(common.Location)}

		if e := model.CheckDepartment(tx, r.Department); e != nil {
			return e
		}
		return tx.Create(&r).Error
	})
	if err == nil {
		select {
		case a.Wake <- struct{}{}:
		default:
		}
	}
	return r, err
}

type Filter struct {
	Year       int    `json:"year"`
	Start      string `json:"start"`
	End        string `json:"end"`
	UserIDs    []uint `json:"user_ids"`
	Department string `json:"department"`
	Search     string `json:"search"`
	Kind       string `json:"kind"`
}

func (f Filter) Validate() error {
	if f.Year != 0 && (f.Year < 1970 || f.Year > 9998) {
		return errors.New("年度范围无效")
	}
	if f.Start != "" {
		if _, e := common.ParseWeek(f.Start); e != nil {
			return e
		}
	}
	if f.End != "" {
		if _, e := common.ParseWeek(f.End); e != nil {
			return e
		}
	}
	if f.Start != "" && f.End != "" && f.Start > f.End {
		return errors.New("开始周不能晚于结束周")
	}
	if len(f.UserIDs) > 10000 {
		return errors.New("选择人数过多")
	}
	return nil
}
func (a *App) Reports(f Filter) ([]model.Report, error) {
	q := a.DB.Model(&model.Report{}).Order("week_start DESC, user_id ASC")
	if f.Year != 0 {
		q = q.Where("year = ?", f.Year)
	}
	if f.Start != "" {
		q = q.Where("week_start >= ?", f.Start)
	}
	if f.End != "" {
		q = q.Where("week_start <= ?", f.End)
	}
	if len(f.UserIDs) > 0 {
		q = q.Where("user_id IN ?", f.UserIDs)
	}
	if f.Department != "" {
		q = q.Where("department = ?", f.Department)
	}
	if f.Search != "" {
		q = q.Where("name LIKE ?", "%"+f.Search+"%")
	}
	rows := []model.Report{}
	err := q.Find(&rows).Error
	return rows, err
}
