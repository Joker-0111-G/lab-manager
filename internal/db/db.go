package db

import (
	"context"
	"fmt"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"lab-manager/internal/config"
	"lab-manager/internal/models"
	"log"
)

var (
	DB  *gorm.DB
	RDB *redis.Client
)

func InitDB() {
	var err error
	DB, err = gorm.Open(mysql.Open(config.AppConfig.Database.DSN), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// 自动迁移
	err = DB.AutoMigrate(&models.User{}, &models.Lab{}, &models.Reservation{})
	if err != nil {
		log.Fatal("Migration failed:", err)
	}

	initAdmin()
}

func InitRedis() {
	RDB = redis.NewClient(&redis.Options{
		Addr:     config.AppConfig.Redis.Addr,
		Password: config.AppConfig.Redis.Password,
		DB:       config.AppConfig.Redis.DB,
	})
	if _, err := RDB.Ping(context.Background()).Result(); err != nil {
		log.Println("Redis connect warning (ensure redis is running):", err)
	}
}

func initAdmin() {
	var count int64
	DB.Model(&models.User{}).Where("account = ?", "admin").Count(&count)
	if count == 0 {
		hash, _ := bcrypt.GenerateFromPassword([]byte("123456"), bcrypt.DefaultCost)
		admin := models.User{
			Role:         "admin",
			Account:      "admin",
			Name:         "系统管理员",
			PasswordHash: string(hash),
			Email:        "joker0111gmj@gmail.com",
			ClassOrDept:  "管理员",
			IsActive:     true,
		}
		DB.Create(&admin)
		fmt.Println(">>> Default Admin Created: admin / 123456")
	}
}