package controller

import (
	"errors"
	"github.com/circodeflow/WeeklyReport/common"
	"github.com/circodeflow/WeeklyReport/middleware"
	"github.com/circodeflow/WeeklyReport/model"
	"github.com/circodeflow/WeeklyReport/service"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"strconv"
	"strings"
	"time"
)

func (h Handler) CurrentWeek(c *gin.Context) { c.JSON(200, common.WeekOf(time.Now())) }
func (h Handler) Submit(c *gin.Context) {
	var p struct {
		Tables     *model.Tables `json:"tables"`
		WeekStart  string        `json:"week_start"`
		Department string        `json:"department"`
		Progress   string        `json:"progress"`
		NextPlan   string        `json:"next_plan"`
	}
	if c.ShouldBindJSON(&p) != nil {
		fail(c, 400, "无效的周报内容")
		return
	}
	r, err := h.App.Submit(middleware.User(c), p.WeekStart, p.Department, p.Progress, p.NextPlan, p.Tables)
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		fail(c, 409, "该周周报已提交，无法再次提交或修改")
		return
	}
	if err != nil {
		fail(c, 400, err.Error())
		return
	}
	c.JSON(201, r)
}
func queryFilter(c *gin.Context) (service.Filter, error) {
	f := service.Filter{Start: c.Query("start"), End: c.Query("end"), Department: c.Query("department"), Search: c.Query("search")}
	if y := c.Query("year"); y != "" {
		n, err := strconv.Atoi(y)
		if err != nil {
			return f, errors.New("年度无效")
		}
		f.Year = n
	}
	if ids := c.Query("user_ids"); ids != "" {
		for _, id := range strings.Split(ids, ",") {
			n, e := strconv.ParseUint(id, 10, 32)
			if e != nil || n == 0 {
				return f, errors.New("人员选择无效")
			}
			f.UserIDs = append(f.UserIDs, uint(n))
		}
	}
	return f, f.Validate()
}
func (h Handler) MyReports(c *gin.Context) {
	f, err := queryFilter(c)
	if err != nil {
		fail(c, 400, err.Error())
		return
	}
	f.UserIDs = []uint{middleware.User(c).ID}
	rows, err := h.App.Reports(f)
	if err != nil {
		fail(c, 500, "读取周报失败")
		return
	}
	c.JSON(200, rows)
}
func (h Handler) Reports(c *gin.Context) {
	f, err := queryFilter(c)
	if err != nil {
		fail(c, 400, err.Error())
		return
	}
	rows, err := h.App.Reports(f)
	if err != nil {
		fail(c, 500, "读取周报失败")
		return
	}
	c.JSON(200, rows)
}
func (h Handler) Users(c *gin.Context) {
	var users []model.User
	q := h.App.DB.Order("name, id")
	if s := c.Query("search"); s != "" {
		q = q.Where("name LIKE ? OR username LIKE ?", "%"+s+"%", "%"+s+"%")
	}
	if q.Find(&users).Error != nil {
		fail(c, 500, "读取用户失败")
		return
	}
	c.JSON(200, users)
}
func (h Handler) Statistics(c *gin.Context) {
	start := c.DefaultQuery("start", common.WeekOf(time.Now()).Start)
	w, err := common.ParseWeek(start)
	if err != nil {
		fail(c, 400, err.Error())
		return
	}
	end, _ := time.ParseInLocation("2006-01-02", w.End, common.Location)
	var users []model.User
	h.App.DB.Where("created_at < ? OR id IN (?)", end.AddDate(0, 0, 1), h.App.DB.Model(&model.Report{}).Select("user_id").Where("week_start = ?", start)).Order("name,id").Find(&users)
	reports, err := h.App.Reports(service.Filter{Start: start, End: start})
	if err != nil {
		fail(c, 500, "读取统计失败")
		return
	}
	c.JSON(200, gin.H{"week": w, "users": users, "reports": reports, "total": len(users), "submitted": len(reports), "missing": len(users) - len(reports)})
}
func (h Handler) Role(c *gin.Context) {
	var p struct {
		Role string `json:"role"`
	}
	if c.ShouldBindJSON(&p) != nil || (p.Role != "admin" && p.Role != "employee") {
		fail(c, 400, "角色无效")
		return
	}
	id, e := strconv.ParseUint(c.Param("id"), 10, 32)
	if e != nil || id == 0 {
		fail(c, 400, "用户无效")
		return
	}
	err := h.App.DB.Transaction(func(tx *gorm.DB) error {
		var u model.User
		if tx.First(&u, uint(id)).Error != nil {
			return errors.New("用户不存在")
		}
		if u.Role == "admin" && p.Role == "employee" {
			var n int64
			tx.Model(&model.User{}).Where("role = ?", "admin").Count(&n)
			if n <= 1 {
				return errors.New("不能降级最后一位管理员")
			}
		}
		if err := tx.Model(&u).Update("role", p.Role).Error; err != nil {
			return err
		}
		return tx.Create(&model.AuditLog{UserID: middleware.User(c).ID, Action: "user.role", Detail: strconv.FormatUint(id, 10) + " " + p.Role}).Error
	})
	if err != nil {
		fail(c, 409, err.Error())
		return
	}
	c.JSON(200, gin.H{"ok": true})
}

func (h Handler) ActiveTemplate(c *gin.Context) {
	start := c.Query("start")
	if _, err := common.ParseWeek(start); err != nil {
		fail(c, 400, err.Error())
		return
	}
	t, err := service.ActiveTemplate(h.App.DB, middleware.User(c), start)
	if err != nil {
		fail(c, 500, "读取模板失败")
		return
	}
	c.JSON(200, t)
}
func (h Handler) Templates(c *gin.Context) {
	var rows []model.ReportTemplate
	if err := h.App.DB.Order("start desc, id desc").Find(&rows).Error; err != nil {
		fail(c, 500, "读取模板失败")
		return
	}
	c.JSON(200, rows)
}
func (h Handler) PublishTemplate(c *gin.Context) {
	var t model.ReportTemplate
	if c.ShouldBindJSON(&t) != nil {
		fail(c, 400, "模板格式错误")
		return
	}
	t.ID = 0
	if err := service.ValidateReportTemplate(&t); err != nil {
		fail(c, 400, err.Error())
		return
	}
	if t.DepartmentID != 0 {
		var d model.Department
		if h.App.DB.First(&d, t.DepartmentID).Error != nil {
			fail(c, 400, "部门不存在")
			return
		}
	}
	if h.App.DB.Create(&t).Error != nil {
		fail(c, 500, "下发失败")
		return
	}
	c.JSON(201, t)
}
