package handlers

import (
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"lab-manager/internal/db"
	"lab-manager/internal/models"
	"net/http"
)

// 1. 显示个人资料页面
func ProfilePage(c *gin.Context) {
	userID := c.GetUint("userID")

	var user models.User
	if err := db.DB.First(&user, userID).Error; err != nil {
		c.String(http.StatusNotFound, "用户不存在")
		return
	}

	c.HTML(http.StatusOK, "user/profile.html", gin.H{
		"User":    user.Name, // 【修改】这里只传名字字符串，修复导航栏显示
		"Profile": user,      // 【新增】这里传完整对象，供页面表单使用
		"Role":    c.GetString("userRole"),
	})
}

// 2. 更新个人资料
func UpdateProfile(c *gin.Context) {
	userID := c.GetUint("userID")
	
	name := c.PostForm("name")
	phone := c.PostForm("phone")
	classDept := c.PostForm("class_or_dept")
	newPassword := c.PostForm("new_password")

	var user models.User
	if err := db.DB.First(&user, userID).Error; err != nil {
		c.String(http.StatusNotFound, "用户不存在")
		return
	}

	user.Name = name
	user.Phone = phone
	user.ClassOrDept = classDept

	if newPassword != "" {
		hash, _ := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
		user.PasswordHash = string(hash)
	}

	if err := db.DB.Save(&user).Error; err != nil {
		c.HTML(http.StatusOK, "user/profile.html", gin.H{
			"User":    user.Name, // 【修改】
			"Profile": user,      // 【修改】
			"Role":    c.GetString("userRole"),
			"Error":   "保存失败，请重试",
		})
		return
	}

	c.HTML(http.StatusOK, "user/profile.html", gin.H{
		"User":    user.Name, // 【修改】
		"Profile": user,      // 【修改】
		"Role":    c.GetString("userRole"),
		"Message": "个人资料更新成功！",
	})
}