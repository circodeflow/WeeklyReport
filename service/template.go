package service

import (
	"errors"
	"github.com/circodeflow/WeeklyReport/common"
	"github.com/circodeflow/WeeklyReport/model"
	"gorm.io/gorm"
	"slices"
	"strings"
	"time"
)

func ValidateReportTemplate(t *model.ReportTemplate) error {
	if _, err := common.ParseWeek(t.Start); err != nil {
		return err
	}
	if t.Mode == "markdown" || (t.Mode == "inherit" && t.DepartmentID != 0) {
		t.Progress = nil
		t.Plan = nil
		return nil
	}
	if t.Mode != "table" {
		return errors.New("无效的填写方式")
	}
	for _, cols := range [][]model.Column{t.Progress, t.Plan} {
		if len(cols) < 1 || len(cols) > 20 {
			return errors.New("每个栏目需要 1 至 20 列")
		}
		names := map[string]bool{}
		for i := range cols {
			c := &cols[i]
			c.Name = strings.TrimSpace(c.Name)
			if !uniqueLabel(names, c.Name) {
				return errors.New("同一栏目列名不能为空、重复或超过 120 字节")
			}
			switch c.Type {
			case "text", "file", "date":
				c.Options = nil
			case "select":
				if len(c.Options) < 1 || len(c.Options) > 50 {
					return errors.New("下拉列需要 1 至 50 个选项")
				}
				seen := map[string]bool{}
				for j, v := range c.Options {
					c.Options[j] = strings.TrimSpace(v)
					if !uniqueLabel(seen, c.Options[j]) {
						return errors.New("选项不能为空、重复或超过 120 字节")
					}
				}
			default:
				return errors.New("未知列类型")
			}
		}
	}
	return nil
}
func uniqueLabel(seen map[string]bool, s string) bool {
	if s == "" || len(s) > 120 || strings.ContainsAny(s, "\r\n") || seen[s] {
		return false
	}
	seen[s] = true
	return true
}

func ActiveTemplate(db *gorm.DB, u model.User, start string) (model.ReportTemplate, error) {
	var d model.Department
	if u.Department != "" {
		if err := db.Where("name = ?", u.Department).Limit(1).Find(&d).Error; err != nil {
			return model.ReportTemplate{}, err
		}
	}
	for _, scope := range []uint{d.ID, 0} {
		var t model.ReportTemplate
		err := db.Where("department_id = ? AND start <= ?", scope, start).Order("start desc, id desc").Limit(1).Find(&t).Error
		if err != nil {
			return t, err
		}
		if t.Mode == "table" {
			return t, nil
		}
		if scope == 0 || t.Mode == "markdown" {
			break
		}
	}
	return model.ReportTemplate{Mode: "markdown"}, nil
}

// Keep a header snapshot for export and render literal cells for Markdown readers.
func renderRows(cols []model.Column, rows *[][]string) (string, error) {
	if len(*rows) == 0 || len(*rows) > 200 {
		return "", errors.New("每个栏目需要 1 至 200 行")
	}
	header := make([]string, len(cols))
	divider := make([]string, len(cols))
	for i, c := range cols {
		header[i] = c.Name
		divider[i] = "---"
	}
	var b strings.Builder
	write := func(row []string) {
		b.WriteString("| ")
		for _, s := range row {
			for _, r := range s {
				if strings.ContainsRune("\\|`*_[]<>~&!", r) {
					b.WriteByte('\\')
				}
				b.WriteRune(r)
			}
			b.WriteString(" | ")
		}
		b.WriteByte('\n')
	}
	write(header)
	write(divider)
	for _, row := range *rows {
		if len(row) != len(cols) {
			return "", errors.New("列数与模板不一致")
		}
		filled := false
		for i, c := range cols {
			v := strings.TrimSpace(row[i])
			row[i] = v
			if v == "" {
				if c.Required {
					return "", errors.New("请填写" + c.Name)
				}
				continue
			}
			filled = true
			if strings.ContainsAny(v, "\r\n") || len(v) > 8000 {
				return "", errors.New("单元格仅支持单行，最多 8000 字节")
			}
			if c.Type == "select" && !slices.Contains(c.Options, v) {
				return "", errors.New("请选择有效的" + c.Name)
			}
			if c.Type == "date" {
				if _, err := time.Parse(time.DateOnly, v); err != nil {
					return "", errors.New("日期格式错误")
				}
			}
		}
		if !filled {
			return "", errors.New("请填写或删除空行")
		}
		write(row)
	}
	*rows = append([][]string{header}, *rows...)
	return b.String(), nil
}
