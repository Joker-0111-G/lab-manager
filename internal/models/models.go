package models

import (
	"database/sql/driver"
	"encoding/json"
	"strings"
	"time"

	"gorm.io/gorm"
)

// JSON 类型支持
type JSON []byte

func (j JSON) Value() (driver.Value, error) {
	if len(j) == 0 {
		return nil, nil
	}
	return string(j), nil
}

func (j *JSON) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}
	s, ok := value.([]byte)
	if !ok {
		s = []byte(value.(string))
	}
	*j = append((*j)[0:0], s...)
	return nil
}

type User struct {
	gorm.Model
	Role         string `gorm:"type:enum('admin','teacher','student');default:'student'"`
	Account      string `gorm:"type:varchar(64);uniqueIndex;not null"`
	Name         string `gorm:"type:varchar(64)"`
	PasswordHash string `gorm:"type:varchar(256)"`
	Email        string `gorm:"type:varchar(128);uniqueIndex"`
	Phone        string `gorm:"type:varchar(32)"`
	ClassOrDept  string `gorm:"type:varchar(128)"`
	IsActive     bool   `gorm:"default:false"` // 默认未激活，需邮件验证
}

type Lab struct {
	gorm.Model
	LabNo      string `gorm:"type:varchar(32);uniqueIndex"`
	Name       string `gorm:"type:varchar(128)"`
	Capacity   int
	SeatLayout JSON   `gorm:"type:json"` // 存储 {"rows": 5, "cols": 6, "disabled": ["1-1"]}
	Location   string `gorm:"type:varchar(128)"`
}

type Reservation struct {
	gorm.Model
	UserID      uint
	User        User
	LabID       uint
	Lab         Lab
	SeatList    JSON      `gorm:"type:json"` // ["1-1", "1-2"]
	PeopleCount int
	StartTime   time.Time
	EndTime     time.Time
	Reason      string    `gorm:"type:text"`
	Status      string    `gorm:"type:enum('pending','approved','rejected','cancelled');default:'pending'"`
	ApproverID  *uint
	ApproveNote string    `gorm:"type:text"`
}

// 【新增】这是一个辅助方法，用于在 HTML 模板中显示漂亮的座位字符串
func (r *Reservation) GetSeatString() string {
	if len(r.SeatList) == 0 {
		return "-"
	}

	// 1. 尝试解析 JSON 数组
	var seats []string
	err := json.Unmarshal(r.SeatList, &seats)
	
	// 2. 如果解析成功，用逗号拼接返回 (例如 "1-1, 1-2")
	if err == nil {
        if len(seats) == 0 {
            return "全选/整间" // 处理空数组情况
        }
		return strings.Join(seats, ", ")
	}

	// 3. 如果解析失败（或者是 null），尝试直接转为字符串
    str := string(r.SeatList)
    if str == "null" {
        return "-"
    }
	return str
}