package controller

import (
	"fmt"
	"github.com/circodeflow/WeeklyReport/common"
	"github.com/circodeflow/WeeklyReport/middleware"
	"github.com/circodeflow/WeeklyReport/model"
	"github.com/circodeflow/WeeklyReport/service"
	"github.com/gin-gonic/gin"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

func (h Handler) Settings(c *gin.Context) {
	s, err := h.App.Settings(false)
	if err != nil {
		fail(c, 500, "读取配置失败")
		return
	}
	c.JSON(200, s)
}
func (h Handler) SaveSettings(c *gin.Context) {
	var s service.Settings
	if c.ShouldBindJSON(&s) != nil {
		fail(c, 400, "配置格式无效")
		return
	}
	if err := h.App.SaveSettings(s); err != nil {
		fail(c, 400, err.Error())
		return
	}
	h.App.Audit(middleware.User(c).ID, "settings.update", "修改系统配置")
	c.JSON(200, gin.H{"ok": true})
}
func (h Handler) TestSMB(c *gin.Context) {
	var s service.SMBConfig
	if c.ShouldBindJSON(&s) != nil {
		fail(c, 400, "配置格式无效")
		return
	}
	if err := h.App.TestSMB(s); err != nil {
		fail(c, 400, "SMB3连接或读写测试失败，请检查主机、方言、凭据和目录权限")
		return
	}
	c.JSON(200, gin.H{"ok": true, "message": "SMB3连接及读写测试通过"})
}
func (h Handler) PreviewExport(c *gin.Context) {
	var f service.Filter
	if c.ShouldBindJSON(&f) != nil {
		fail(c, 400, "导出条件无效")
		return
	}
	p, err := h.App.Preview(f)
	if err != nil {
		fail(c, 400, err.Error())
		return
	}
	c.JSON(200, p)
}
func (h Handler) Export(c *gin.Context) {
	var f service.Filter
	if c.ShouldBindJSON(&f) != nil {
		fail(c, 400, "导出条件无效")
		return
	}
	j, err := h.App.QueueExport(middleware.User(c).ID, f)
	if err != nil {
		fail(c, 400, err.Error())
		return
	}
	c.JSON(202, j)
}
func (h Handler) ExportJob(c *gin.Context) {
	var j model.ExportJob
	if h.App.DB.First(&j, "id = ?", c.Param("id")).Error != nil {
		fail(c, 404, "导出任务不存在")
		return
	}
	c.JSON(200, j)
}
func (h Handler) Exports(c *gin.Context) {
	var rows []model.ExportJob
	h.App.DB.Order("created_at DESC").Limit(30).Find(&rows)
	c.JSON(200, rows)
}
func (h Handler) Backup(c *gin.Context) {
	// VACUUM INTO creates a transactionally consistent SQLite snapshot, including WAL contents.
	dir, err := os.MkdirTemp(h.App.DataDir, "backup-")
	if err != nil {
		fail(c, 500, "无法创建备份目录")
		return
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "weekly-report.sqlite")
	if err = h.App.DB.Exec("VACUUM INTO ?", file).Error; err != nil {
		fail(c, 500, "数据库备份失败，请稍后重试")
		return
	}
	h.App.Audit(middleware.User(c).ID, "database.backup", "下载数据库备份")
	info, err := os.Stat(file)
	if err != nil {
		fail(c, 500, "读取备份失败")
		return
	}
	c.Header("Cache-Control", "no-store")
	c.Header("Content-Length", strconv.FormatInt(info.Size(), 10))
	c.FileAttachment(file, fmt.Sprintf("weekly-report-%s.sqlite", time.Now().In(common.Location).Format("20060102-150405")))
}
