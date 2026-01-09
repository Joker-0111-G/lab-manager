package handlers

import (
	"encoding/json"
	"lab-manager/internal/db"
	"lab-manager/internal/models"
	"lab-manager/internal/utils"
	"net/http"
	"strings"
	"time"
	"fmt"
	"github.com/gin-gonic/gin"
)

// 提交预约
func CreateReservation(c *gin.Context) {
    labIDStr := c.PostForm("lab_id")
    seatStr := c.PostForm("seats")
    reason := c.PostForm("reason")
    startStr := c.PostForm("start_time")
    endStr := c.PostForm("end_time")

    userID := c.GetUint("userID")
    userRole := c.GetString("userRole")

    // 1. 时间解析与校验
    layout := "2006-01-02T15:04"
    startTime, err1 := time.Parse(layout, startStr)
    endTime, err2 := time.Parse(layout, endStr)

    if err1 != nil || err2 != nil {
        c.Data(http.StatusOK, "text/html; charset=utf8", []byte(`<script>alert("时间格式错误");window.history.back();</script>`))
        return
    }

    // 【关键修复】检查结束时间是否晚于开始时间，且至少间隔 10 分钟
    if !endTime.After(startTime.Add(10 * time.Minute)) {
        c.Data(http.StatusOK, "text/html; charset=utf8", []byte(`<script>alert("预约失败：结束时间必须晚于开始时间至少10分钟！");window.history.back();</script>`))
        return
    }

    // 2. 解析当前请求的座位
    var currentSeats []string
    // 如果是 All，则视为占用所有
    if strings.ToLower(seatStr) == "all" {
        if userRole == "student" {
            c.Data(http.StatusOK, "text/html; charset=utf8", []byte(`<script>alert("学生无法使用全选功能");window.history.back();</script>`))
            return
        }
        currentSeats = []string{"All"}
    } else {
        parts := strings.Split(seatStr, ",")
        for _, p := range parts {
            cleanSeat := strings.TrimSpace(p)
            if cleanSeat != "" {
                currentSeats = append(currentSeats, cleanSeat)
            }
        }
        if len(currentSeats) == 0 {
             c.Data(http.StatusOK, "text/html; charset=utf8", []byte(`<script>alert("请至少选择一个座位");window.history.back();</script>`))
             return
        }
        if userRole == "student" && len(currentSeats) > 1 {
            c.Data(http.StatusOK, "text/html; charset=utf8", []byte(`<script>alert("学生单次仅限预约一个座位");window.history.back();</script>`))
            return
        }
    }
    seatBytes, _ := json.Marshal(currentSeats)

    // 3. --- 冲突检测 ---
    fmt.Printf(">>> 开始冲突检测: Lab=%s, Time=%v - %v\n", labIDStr, startTime, endTime)
    
    var conflicts []models.Reservation
    // 查询条件：同一实验室 + 状态有效(待定/已通过) + 时间有重叠
    // 时间重叠逻辑：(StartA < EndB) AND (EndA > StartB)
    db.DB.Where("lab_id = ? AND status IN ? AND start_time < ? AND end_time > ?",
        labIDStr,
        []string{"pending", "approved"},
        endTime,   // 现有记录开始时间 < 新结束
        startTime, // 现有记录结束时间 > 新开始
    ).Find(&conflicts)

    isConflict := false
    for _, res := range conflicts {
        var existingSeats []string
        _ = json.Unmarshal(res.SeatList, &existingSeats)

        fmt.Printf(">>> 发现时间重叠记录 ID: %d, Seats: %v\n", res.ID, existingSeats)

        // 检查座位交集
        if contains(existingSeats, "All") || contains(currentSeats, "All") {
            isConflict = true
            break
        }
        for _, s1 := range currentSeats {
            for _, s2 := range existingSeats {
                if s1 == s2 {
                    isConflict = true
                    fmt.Printf(">>> 座位冲突: %s\n", s1)
                    break
                }
            }
            if isConflict { break }
        }
        if isConflict { break }
    }

    if isConflict {
        c.Data(http.StatusOK, "text/html; charset=utf8", []byte(`
            <script>
                alert("预约失败：该时段所选座位已被占用！");
                window.history.back();
            </script>
        `))
        return
    }

    // 4. 保存数据库
    var lab models.Lab
    db.DB.First(&lab, labIDStr)

    res := models.Reservation{
        UserID:      userID,
        LabID:       lab.ID,
        SeatList:    seatBytes,
        PeopleCount: len(currentSeats),
        StartTime:   startTime,
        EndTime:     endTime,
        Reason:      reason,
        Status:      "pending", // 默认为待审批
    }

    db.DB.Create(&res)
    c.Redirect(http.StatusFound, "/reservations")
}

// 辅助函数保持不变
func contains(slice []string, item string) bool {
    for _, s := range slice {
        if strings.EqualFold(s, item) {
            return true
        }
    }
    return false
}

// 预约列表
func ReservationList(c *gin.Context) {
	userID := c.GetUint("userID")
	userRole := c.GetString("userRole")
	
	var resList []models.Reservation
	tx := db.DB.Preload("User").Preload("Lab")

	if userRole != "admin" {
		tx = tx.Where("user_id = ?", userID)
	}
	tx.Order("created_at desc").Find(&resList)

	c.HTML(http.StatusOK, "reservations/list.html", gin.H{
		"Reservations": resList,
		"Role":         userRole,
	})
}

// 审批
func ApproveReservation(c *gin.Context) {
	id := c.Param("id")
	action := c.PostForm("action") // approve or reject
	note := c.PostForm("note")
	adminID := c.GetUint("userID")

	status := "rejected"
	if action == "approve" {
		status = "approved"
	}

	var res models.Reservation
	if err := db.DB.First(&res, id).Error; err == nil {
		res.Status = status
		res.ApproverID = &adminID
		res.ApproveNote = note
		db.DB.Save(&res)

		// 获取用户邮箱并通知
		var user models.User
		db.DB.First(&user, res.UserID)
		go utils.SendEmail(user.Email, "预约审批结果通知", "您的预约已变更状态为: "+status)
	}

	c.Redirect(http.StatusFound, "/reservations")
}