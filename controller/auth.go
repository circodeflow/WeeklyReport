package controller

import (
	"errors"
	"github.com/circodeflow/WeeklyReport/common"
	"github.com/circodeflow/WeeklyReport/middleware"
	"github.com/circodeflow/WeeklyReport/model"
	"github.com/circodeflow/WeeklyReport/service"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

type Handler struct{ App *service.App }

func fail(c *gin.Context, code int, msg string) { middleware.Error(c, code, msg) }
func (h Handler) SetupStatus(c *gin.Context) {
	var n int64
	if h.App.DB.Model(&model.User{}).Count(&n).Error != nil {
		fail(c, 500, "无法读取系统状态")
		return
	}
	c.JSON(200, gin.H{"initialized": n > 0, "timezone": "Asia/Shanghai"})
}

type credentials struct {
	Username   string `json:"username"`
	Password   string `json:"password"`
	Name       string `json:"name"`
	Department string `json:"department"`
}

var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9_.-]{3,32}$`)

func (h Handler) createUser(c *gin.Context, setup bool) {
	if !h.App.AllowAttempt(c.ClientIP()) {
		fail(c, 429, "操作过于频繁，请15分钟后重试")
		return
	}
	var p credentials
	if c.ShouldBindJSON(&p) != nil {
		fail(c, 400, "无效的注册信息")
		return
	}
	p.Username = strings.TrimSpace(p.Username)
	p.Name = strings.TrimSpace(p.Name)
	p.Department = strings.TrimSpace(p.Department)
	if !usernamePattern.MatchString(p.Username) || len(p.Password) < 8 || len(p.Password) > 72 || utf8.RuneCountInString(p.Name) < 1 || utf8.RuneCountInString(p.Name) > 80 || utf8.RuneCountInString(p.Department) > 100 {
		fail(c, 400, "用户名需为3–32位字母、数字或._-，密码需为8–72字节，姓名必填且不超过80字")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(p.Password), bcrypt.DefaultCost)
	if err != nil {
		fail(c, 500, "无法创建账号")
		return
	}
	u := model.User{Username: p.Username, Password: string(hash), Name: p.Name, Department: p.Department, Role: "employee"}
	err = h.App.DB.Transaction(func(tx *gorm.DB) error {
		var n int64
		if e := tx.Model(&model.User{}).Count(&n).Error; e != nil {
			return e
		}
		if setup {
			if n > 0 {
				return errors.New("initialized")
			}
			u.Role = "admin"
		} else if n == 0 {
			return errors.New("uninitialized")
		}
		if e := model.CheckDepartment(tx, u.Department); e != nil {
			return e
		}
		return tx.Create(&u).Error
	})
	if err != nil {
		switch {
		case errors.Is(err, model.ErrDepartment):
			fail(c, 400, err.Error())
		case err.Error() == "initialized":
			fail(c, 409, "系统已完成初始化")
		case err.Error() == "uninitialized":
			fail(c, 409, "请先完成系统初始化")
		case errors.Is(err, gorm.ErrDuplicatedKey):
			fail(c, 409, "用户名已存在")
		default:
			fail(c, 500, "创建账号失败")
		}
		return
	}
	h.App.Audit(u.ID, "user.create", u.Username)
	h.session(c, u)
}
func (h Handler) Setup(c *gin.Context)    { h.createUser(c, true) }
func (h Handler) Register(c *gin.Context) { h.createUser(c, false) }
func (h Handler) session(c *gin.Context, u model.User) {
	token := common.RandomToken()
	csrf := common.RandomToken()
	s := model.Session{Token: common.Hash(token), UserID: u.ID, CSRF: csrf, ExpiresAt: time.Now().Add(7 * 24 * time.Hour)}
	h.App.DB.Where("expires_at < ?", time.Now()).Delete(&model.Session{})
	if h.App.DB.Create(&s).Error != nil {
		fail(c, 500, "无法创建登录会话")
		return
	}
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("weekly_session", token, 7*24*3600, "/", "", h.App.SecureCookie, true)
	h.authResponse(c, u, csrf)
}
func (h Handler) Login(c *gin.Context) {
	if !h.App.AllowAttempt(c.ClientIP()) {
		fail(c, 429, "登录尝试过多，请15分钟后重试")
		return
	}
	var p credentials
	if c.ShouldBindJSON(&p) != nil {
		fail(c, 400, "请输入用户名和密码")
		return
	}
	var u model.User
	if h.App.DB.First(&u, "username = ?", strings.TrimSpace(p.Username)).Error != nil || bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(p.Password)) != nil {
		fail(c, 401, "用户名或密码错误")
		return
	}
	h.session(c, u)
}
func (h Handler) Me(c *gin.Context) {
	s := c.MustGet("session").(model.Session)
	h.authResponse(c, middleware.User(c), s.CSRF)
}
func (h Handler) Logout(c *gin.Context) {
	s := c.MustGet("session").(model.Session)
	h.App.DB.Delete(&s)
	c.SetCookie("weekly_session", "", -1, "/", "", h.App.SecureCookie, true)
	c.JSON(200, gin.H{"ok": true})
}

func (h Handler) authResponse(c *gin.Context, u model.User, csrf string) {
	settings, err := h.App.Settings(false)
	if err != nil {
		fail(c, 500, "读取周报权限失败")
		return
	}
	c.JSON(200, gin.H{"user": u, "csrf_token": csrf, "can_browse_reports": u.Role == "admin" || settings.ReportsVisibleToMembers})
}
