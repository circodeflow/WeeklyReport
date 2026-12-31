package router

import (
	"github.com/circodeflow/WeeklyReport/controller"
	"github.com/circodeflow/WeeklyReport/middleware"
	"github.com/circodeflow/WeeklyReport/service"
	"github.com/gin-gonic/gin"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
)

func sameOrigin(originHost, requestHost string) bool {
	if originHost == requestHost {
		return true
	}
	for _, item := range strings.Split(os.Getenv("CORS_ALLOWED_ORIGINS"), ",") {
		if strings.TrimSpace(item) == originHost {
			return true
		}
	}
	oh, _, oe := net.SplitHostPort(originHost)
	rh, _, re := net.SplitHostPort(requestHost)
	return oe == nil && re == nil && oh == rh && (oh == "localhost" || oh == "127.0.0.1" || oh == "::1")
}

func New(a *service.App, assets fs.FS) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	r.SetTrustedProxies(nil)
	r.Use(func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "same-origin")
		c.Header("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: https:; font-src 'self' data:; connect-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'")
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			c.Header("Cache-Control", "no-store")
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 512*1024)
		}
		if c.Request.Method != "GET" && c.Request.Method != "HEAD" && c.Request.Method != "OPTIONS" {
			if origin := c.GetHeader("Origin"); origin != "" {
				u, err := url.Parse(origin)
				if err != nil || !sameOrigin(u.Host, c.Request.Host) {
					middleware.Error(c, 403, "请求来源无效")
					return
				}
			}
		}
		c.Next()
	})
	h := controller.Handler{App: a}
	api := r.Group("/api")
	api.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"ok": true}) })
	api.GET("/departments", h.Departments)
	api.GET("/setup/status", h.SetupStatus)
	api.POST("/setup", h.Setup)
	api.POST("/auth/register", h.Register)
	api.POST("/auth/login", h.Login)
	auth := api.Group("", middleware.Auth(a))
	auth.GET("/auth/me", h.Me)
	auth.POST("/auth/logout", h.Logout)
	auth.GET("/weeks/current", h.CurrentWeek)
	auth.GET("/report-template", h.ActiveTemplate)
	auth.GET("/reports/me", h.MyReports)
	auth.POST("/reports", h.Submit)
	browse := auth.Group("/browse", middleware.BrowseReports(a))
	browse.GET("/users", h.Users)
	browse.GET("/reports", h.Reports)
	browse.GET("/reports/statistics", h.Statistics)
	admin := auth.Group("/admin", middleware.Admin())
	admin.POST("/departments", h.ChangeDepartment)
	admin.PUT("/departments/:id", h.ChangeDepartment)
	admin.DELETE("/departments/:id", h.ChangeDepartment)
	admin.PATCH("/users/:id/department", h.ChangeDepartment)
	admin.GET("/users", h.Users)
	admin.PATCH("/users/:id/role", h.Role)
	admin.GET("/reports", h.Reports)
	admin.GET("/reports/statistics", h.Statistics)
	admin.GET("/report-templates", h.Templates)
	admin.POST("/report-templates", h.PublishTemplate)
	admin.GET("/settings", h.Settings)
	admin.PUT("/settings", h.SaveSettings)
	admin.POST("/smb/test", h.TestSMB)
	schedules := admin.Group("/export-schedules")
	schedules.GET("", h.Schedules)
	schedules.POST("", h.ChangeSchedule)
	schedules.POST("/preview", h.SchedulePreview)
	schedules.PUT("/:id", h.ChangeSchedule)
	schedules.DELETE("/:id", h.ChangeSchedule)
	schedules.POST("/:id/run", h.ChangeSchedule)
	schedules.GET("/:id/history", h.ScheduleHistory)
	schedules.POST("/:id/retry/:job", h.ChangeSchedule)
	admin.POST("/exports/preview", h.PreviewExport)
	admin.POST("/exports", h.Export)
	admin.GET("/exports", h.Exports)
	admin.GET("/exports/:id", h.ExportJob)
	admin.GET("/backup", h.Backup)
	r.NoRoute(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			middleware.Error(c, 404, "接口不存在")
			return
		}
		if c.Request.Method != "GET" && c.Request.Method != "HEAD" {
			c.Status(405)
			return
		}
		if assets == nil {
			c.String(200, "WeeklyReport API is running. Start frontend with make dev-web.")
			return
		}
		file := strings.TrimPrefix(c.Request.URL.Path, "/")
		if file == "" {
			file = "index.html"
		}
		b, err := fs.ReadFile(assets, file)
		if err != nil {
			if strings.HasPrefix(file, "assets/") {
				c.Status(404)
				return
			}
			b, err = fs.ReadFile(assets, "index.html")
			if err != nil {
				c.Status(404)
				return
			}
			file = "index.html"
		}
		content := "text/html; charset=utf-8"
		if strings.HasSuffix(file, ".js") {
			content = "text/javascript; charset=utf-8"
		}
		if strings.HasSuffix(file, ".css") {
			content = "text/css; charset=utf-8"
		}
		if strings.HasSuffix(file, ".svg") {
			content = "image/svg+xml"
		}
		c.Data(200, content, b)
	})
	return r
}
