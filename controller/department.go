package controller

import (
	"errors"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/circodeflow/WeeklyReport/middleware"
	"github.com/circodeflow/WeeklyReport/model"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Registration only needs the list of available names, never the staff directory.
func (h Handler) Departments(c *gin.Context) {
	departments := []model.Department{}
	if h.App.DB.Order("name").Find(&departments).Error != nil {
		fail(c, 500, "无法加载部门列表")
		return
	}
	c.JSON(200, departments)
}

var errOccupied = errors.New("该部门仍有成员，请先调整成员的所属部门")

func (h Handler) ChangeDepartment(c *gin.Context) {
	var input struct {
		Name string `json:"name"`
	}
	method := c.Request.Method
	if method != "DELETE" {
		if c.ShouldBindJSON(&input) != nil {
			fail(c, 400, "请提供部门名称")
			return
		}
		input.Name = strings.TrimSpace(input.Name)
		if (input.Name == "" && method != "PATCH") || utf8.RuneCountInString(input.Name) > 100 || strings.IndexFunc(input.Name, unicode.IsControl) >= 0 {
			fail(c, 400, "部门名称应为 1–100 个字符")
			return
		}
	}
	var id uint64
	if method != "POST" {
		var err error
		id, err = strconv.ParseUint(c.Param("id"), 10, 32)
		if err != nil || id == 0 {
			fail(c, 400, "无效的编号")
			return
		}
	}
	err := h.App.DB.Transaction(func(tx *gorm.DB) error {
		log := model.AuditLog{UserID: middleware.User(c).ID, Action: "department." + method, Detail: c.Param("id") + " " + input.Name}
		switch method {
		case "POST":
			if e := tx.Create(&model.Department{Name: input.Name}).Error; e != nil {
				return e
			}
		case "PATCH":
			if e := model.CheckDepartment(tx, input.Name); e != nil {
				return e
			}
			var user model.User
			if e := tx.First(&user, id).Error; e != nil {
				return e
			}
			if e := tx.Model(&user).Update("department", input.Name).Error; e != nil {
				return e
			}
		default:
			var dept model.Department
			if e := tx.First(&dept, id).Error; e != nil {
				return e
			}
			log.Detail = dept.Name + " → " + input.Name
			members := tx.Model(&model.User{}).Where("department = ?", dept.Name)
			if method == "DELETE" {
				var count int64
				if e := members.Count(&count).Error; e != nil {
					return e
				}
				if count > 0 {
					return errOccupied
				}
				if e := tx.Delete(&dept).Error; e != nil {
					return e
				}
			} else {
				if e := tx.Model(&dept).Update("name", input.Name).Error; e != nil {
					return e
				}
				if e := members.Update("department", input.Name).Error; e != nil {
					return e
				}
			}
		}
		return tx.Create(&log).Error
	})
	switch {
	case err == nil:
		c.JSON(200, gin.H{"ok": true})
	case errors.Is(err, gorm.ErrDuplicatedKey):
		fail(c, 409, "部门名称已存在")
	case errors.Is(err, gorm.ErrRecordNotFound):
		fail(c, 404, "部门或成员不存在")
	case errors.Is(err, errOccupied), errors.Is(err, model.ErrDepartment):
		fail(c, 409, err.Error())
	default:
		fail(c, 500, "保存部门信息失败")
	}
}
