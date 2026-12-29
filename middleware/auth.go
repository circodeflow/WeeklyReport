package middleware

import (
	"crypto/subtle"
	"github.com/circodeflow/WeeklyReport/common"
	"github.com/circodeflow/WeeklyReport/model"
	"github.com/circodeflow/WeeklyReport/service"
	"github.com/gin-gonic/gin"
	"net/http"
	"time"
)

func Error(c *gin.Context, status int, message string) {
	c.AbortWithStatusJSON(status, gin.H{"error": message})
}
func Auth(a *service.App) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie("weekly_session")
		if err != nil {
			Error(c, 401, "请先登录")
			return
		}
		var s model.Session
		if err = a.DB.First(&s, "token = ? AND expires_at > ?", common.Hash(token), time.Now()).Error; err != nil {
			Error(c, 401, "登录已过期，请重新登录")
			return
		}
		var u model.User
		if a.DB.First(&u, s.UserID).Error != nil {
			Error(c, 401, "账号不存在")
			return
		}
		if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
			if subtle.ConstantTimeCompare([]byte(c.GetHeader("X-CSRF-Token")), []byte(s.CSRF)) != 1 {
				Error(c, 403, "安全令牌已失效，请刷新页面")
				return
			}
		}
		c.Set("user", u)
		c.Set("session", s)
		c.Next()
	}
}
func Admin() gin.HandlerFunc {
	return func(c *gin.Context) {
		if User(c).Role != "admin" {
			Error(c, 403, "需要管理员权限")
			return
		}
		c.Next()
	}
}
func User(c *gin.Context) model.User { return c.MustGet("user").(model.User) }

// BrowseReports checks the current setting on every request so revocation is immediate.
func BrowseReports(a *service.App) gin.HandlerFunc {
	return func(c *gin.Context) {
		if User(c).Role == "admin" {
			c.Next()
			return
		}
		settings, err := a.Settings(false)
		if err != nil {
			Error(c, 500, "读取周报权限失败")
			return
		}
		if !settings.ReportsVisibleToMembers {
			Error(c, 403, "管理员尚未开启全员周报可见")
			return
		}
		c.Next()
	}
}
