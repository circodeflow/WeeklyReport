package controller

import (
	"fmt"
	"github.com/circodeflow/WeeklyReport/common"
	"github.com/circodeflow/WeeklyReport/middleware"
	"github.com/circodeflow/WeeklyReport/model"
	"github.com/circodeflow/WeeklyReport/service"
	"github.com/gin-gonic/gin"
	"strconv"
	"time"
)

func (h Handler) Schedules(c *gin.Context) {
	var all []model.ExportSchedule
	if h.App.DB.Order("id DESC").Find(&all).Error != nil {
		fail(c, 500, "读取计划失败")
		return
	}
	list := []gin.H{}
	for _, s := range all {
		p, err := h.App.PreviewSchedule(s.Rules, time.Now())
		item := gin.H{"id": s.ID, "rules": s.Rules, "preview": p}
		if err != nil {
			item["error"] = err.Error()
		}
		var last []model.ExportJob
		h.App.DB.Omit("snapshot").Where("schedule_id=?", s.ID).Order("created_at DESC").Limit(1).Find(&last)
		if len(last) > 0 {
			item["last"] = last[0]
		}
		list = append(list, item)
	}
	c.JSON(200, list)
}
func (h Handler) SchedulePreview(c *gin.Context) {
	var r model.ExportRules
	if c.ShouldBindJSON(&r) != nil {
		fail(c, 400, "计划配置无效")
		return
	}
	p, err := h.App.PreviewSchedule(r, time.Now())
	if err != nil {
		fail(c, 400, err.Error())
		return
	}
	c.JSON(200, p)
}
func (h Handler) ChangeSchedule(c *gin.Context) {
	a := h.App
	a.ScheduleMu.Lock()
	defer a.ScheduleMu.Unlock()
	uid := middleware.User(c).ID
	var s model.ExportSchedule
	if raw := c.Param("id"); raw != "" {
		id, e := strconv.ParseUint(raw, 10, 32)
		if e != nil || a.DB.First(&s, "id=?", id).Error != nil {
			fail(c, 404, "计划不存在")
			return
		}
	}
	s.Owner = uid
	var err error
	switch {
	case c.Param("job") != "":
		err = a.RetrySchedule(s.ID, c.Param("job"))
	case c.Request.Method == "DELETE":
		err = a.DB.Delete(&s).Error
	case c.Request.Method == "POST" && s.ID != 0:
		err = a.RunNow(s)
	default:
		var r model.ExportRules
		if c.ShouldBindJSON(&r) != nil {
			fail(c, 400, "计划配置无效")
			return
		}
		if err = service.ValidateRules(r); err == nil {
			s.Rules = r
			err = a.DB.Save(&s).Error
		}
	}
	if err != nil {
		fail(c, 400, err.Error())
		return
	}
	a.Audit(uid, "schedule."+c.Request.Method, fmt.Sprint(s.ID, " ", c.FullPath(), " ", c.Param("job")))
	select {
	case a.Wake <- struct{}{}:
	default:
	}
	c.JSON(200, s)
}
func (h Handler) ScheduleHistory(c *gin.Context) {
	var jobs []model.ExportJob
	id, e := strconv.ParseUint(c.Param("id"), 10, 32)
	if e != nil || id == 0 {
		fail(c, 400, "计划编号无效")
		return
	}
	q := h.App.DB.Omit("snapshot").Where("schedule_id=?", id)
	if day := c.Query("day"); day != "" {
		start, e := time.ParseInLocation("2006-01-02", day, common.Location)
		if e != nil {
			fail(c, 400, "日期无效")
			return
		}
		q = q.Where("created_at >= ? AND created_at < ?", start.Local(), start.AddDate(0, 0, 1).Local())
	}
	if status := c.Query("status"); status != "" {
		q = q.Where("status=?", status)
	}
	if err := q.Order("created_at DESC").Limit(100).Find(&jobs).Error; err != nil {
		fail(c, 500, "获取记录失败")
		return
	}
	c.JSON(200, jobs)
}
