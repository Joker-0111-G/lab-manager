package handlers

import (
	"context" // 必须引入 context
	"fmt"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"lab-manager/internal/db"
	"lab-manager/internal/models"
	"lab-manager/internal/utils"
	"math/rand"
	"net/http"
	"time"
)

// 1. 发送验证码接口
func SendEmailCode(c *gin.Context) {
	email := c.PostForm("email")
	if email == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "邮箱不能为空"})
		return
	}

	// 检查邮箱是否已被注册
	var count int64
	db.DB.Model(&models.User{}).Where("email = ?", email).Count(&count)
	if count > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "该邮箱已注册，请直接登录"})
		return
	}

	// 生成6位随机验证码
	rnd := rand.New(rand.NewSource(time.Now().UnixNano()))
	code := fmt.Sprintf("%06v", rnd.Int31n(1000000))

	// 存入 Redis (Key: verify_code:邮箱, Value: 验证码, 过期: 5分钟)
	ctx := context.Background()
	err := db.RDB.Set(ctx, "verify_code:"+email, code, 5*time.Minute).Err()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "系统缓存错误"})
		return
	}

	// 发送邮件
	err = utils.SendEmail(email, "注册验证码 - 实验室管理平台", 
		fmt.Sprintf("您的注册验证码是：<b>%s</b><br>有效期5分钟，请勿泄露。", code))
	
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "邮件发送失败，请检查邮箱地址或稍后重试"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "验证码已发送"})
}

// 2. 注册页面
func RegisterPage(c *gin.Context) {
	c.HTML(http.StatusOK, "auth/register.html", gin.H{})
}

// 定义一个简单的教师注册密钥 (实际项目中应放在配置文件或环境变量中)
const TeacherSecretKey = "XATU-TEACHER"

// 3. 注册提交逻辑 (增加验证码校验)
func Register(c *gin.Context) {
	// 1. 获取基础表单数据
	role := c.PostForm("role")           // 获取角色
	inviteCode := c.PostForm("invite_code") // 获取邀请码
	account := c.PostForm("account")
	email := c.PostForm("email")
	password := c.PostForm("password")
	name := c.PostForm("name")
	code := c.PostForm("code")

	// 2. 校验邮箱验证码 (逻辑不变)
	ctx := context.Background()
	cachedCode, err := db.RDB.Get(ctx, "verify_code:"+email).Result()
	if err != nil || cachedCode == "" {
		c.HTML(http.StatusOK, "auth/register.html", gin.H{"Error": "验证码已过期或未发送"})
		return
	}
	if cachedCode != code {
		c.HTML(http.StatusOK, "auth/register.html", gin.H{"Error": "验证码错误"})
		return
	}

	// 3. --- [新增] 教师身份校验 ---
	finalRole := "student" // 默认为学生
	if role == "teacher" {
		if inviteCode != TeacherSecretKey {
			c.HTML(http.StatusOK, "auth/register.html", gin.H{"Error": "教师邀请码错误，无法注册为教师"})
			return
		}
		finalRole = "teacher"
	}

	// 4. 检查账号冲突
	var exists int64
	db.DB.Model(&models.User{}).Where("account = ?", account).Count(&exists)
	if exists > 0 {
		c.HTML(http.StatusOK, "auth/register.html", gin.H{"Error": "该学号/工号已存在"})
		return
	}

	// 5. 创建用户
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	
	user := models.User{
		Account:      account,
		Email:        email,
		Name:         name,
		PasswordHash: string(hash),
		Role:         finalRole, // 使用最终确定的角色
		IsActive:     true,
	}

	if err := db.DB.Create(&user).Error; err != nil {
		c.HTML(http.StatusOK, "auth/register.html", gin.H{"Error": "数据库错误"})
		return
	}

	db.RDB.Del(ctx, "verify_code:"+email)
	c.Redirect(http.StatusFound, "/auth/login")
}
func LoginPage(c *gin.Context) {
	c.HTML(http.StatusOK, "auth/login.html", gin.H{})
}

func Login(c *gin.Context) {
	account := c.PostForm("account")
	password := c.PostForm("password")

	var user models.User
	if err := db.DB.Where("account = ?", account).First(&user).Error; err != nil {
		c.HTML(http.StatusOK, "auth/login.html", gin.H{"Error": "账号不存在"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		c.HTML(http.StatusOK, "auth/login.html", gin.H{"Error": "密码错误"})
		return
	}

	token, _ := utils.GenerateToken(user.ID, user.Role, user.Name)
	c.SetCookie("token", token, 3600*24, "/", "", false, true)
	
	c.Redirect(http.StatusFound, "/labs")
}

func Logout(c *gin.Context) {
	c.SetCookie("token", "", -1, "/", "", false, true)
	c.Redirect(http.StatusFound, "/auth/login")
}

