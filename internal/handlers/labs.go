package handlers

import (
	"encoding/json"
	"github.com/gin-gonic/gin"
	"lab-manager/internal/db"
	"lab-manager/internal/models"
	"net/http"
	"strconv"
)

// 列表页
func LabList(c *gin.Context) {
	var labs []models.Lab
	db.DB.Find(&labs)
	
	userRole := c.GetString("userRole")
	c.HTML(http.StatusOK, "labs/labs.html", gin.H{
		"Labs": labs, 
		"Role": userRole,
		"User": c.GetString("userName"),
	})
}

// 详情页
func LabDetail(c *gin.Context) {
	id := c.Param("id")
	var lab models.Lab
	db.DB.First(&lab, id)

	c.HTML(http.StatusOK, "labs/lab_detail.html", gin.H{
		"Lab": lab,
		"Role": c.GetString("userRole"),
	})
}

// AI 助手 (Mock)
func AIChat(c *gin.Context) {
	var req struct {
		Prompt string `json:"prompt"`
	}
	if err := c.BindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "bad request"})
		return
	}

	// 模拟国内 AI 响应
	response := "根据您的需求，建议您预约 302 实验室，那里下午比较空闲。"
	// 这里可以接入实际的百度文心一言 API
	
	c.JSON(200, gin.H{"reply": response})
}

// 管理员添加实验室
func CreateLab(c *gin.Context) {
	labNo := c.PostForm("lab_no")
	name := c.PostForm("name")
	capStr := c.PostForm("capacity")
	capacity, _ := strconv.Atoi(capStr)
	
	// 简单布局 JSON
	layout := map[string]interface{}{
		"rows": 5,
		"cols": capacity / 5,
	}
	layoutBytes, _ := json.Marshal(layout)

	lab := models.Lab{
		LabNo:      labNo,
		Name:       name,
		Capacity:   capacity,
		SeatLayout: layoutBytes,
		Location:   "综合楼",
	}
	db.DB.Create(&lab)
	c.Redirect(http.StatusFound, "/labs")
}