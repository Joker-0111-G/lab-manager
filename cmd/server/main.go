package main

import (
	"github.com/gin-gonic/gin"
	"lab-manager/internal/config"
	"lab-manager/internal/db"
	"lab-manager/internal/handlers"
	"lab-manager/internal/middleware"
	"net/http"
)

func main() {
	// 1. Load Config
	config.LoadConfig("config.yaml")

	// 2. Init DB & Redis
	db.InitDB()
	db.InitRedis()

	// 3. Setup Router
	r := gin.Default()
	
	// Load Templates
	r.LoadHTMLGlob("templates/**/*")
	r.Static("/static", "./static")

	// Public Routes
	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", gin.H{})
	})
	
	authGroup := r.Group("/auth")
	{
		authGroup.GET("/login", handlers.LoginPage)
		authGroup.POST("/login", handlers.Login)
		authGroup.GET("/register", handlers.RegisterPage)
		authGroup.POST("/register", handlers.Register)
		// [新增] 发送验证码接口
		authGroup.POST("/send-code", handlers.SendEmailCode) 
		authGroup.GET("/logout", handlers.Logout)
	}

	// Protected Routes
	api := r.Group("/")
	api.Use(middleware.AuthMiddleware())
	{
		// Labs
		api.GET("/labs", handlers.LabList)
		api.GET("/labs/:id", handlers.LabDetail)
		api.POST("/labs", middleware.RoleMiddleware("admin"), handlers.CreateLab)

		// Reservations
		api.GET("/reservations", handlers.ReservationList)
		api.POST("/reservations", handlers.CreateReservation)
		api.POST("/reservations/:id/approve", middleware.RoleMiddleware("admin"), handlers.ApproveReservation)
		
		// [新增] 个人资料
		api.GET("/profile", handlers.ProfilePage)
		api.POST("/profile", handlers.UpdateProfile)

		// AI
		api.POST("/ai/chat", handlers.AIChat)
	}

	r.Run(config.AppConfig.Server.Port)
}