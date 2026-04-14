package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// Device định nghĩa thông tin của một con điện thoại chạy Python client
type Device struct {
	ID         bson.ObjectID `bson:"_id,omitempty" json:"id"`
	DeviceID   string        `bson:"device_id" json:"device_id"` // Mã định danh riêng biệt (ví dụ: IMEI hoặc UUID)
	Name       string        `bson:"name" json:"name"`           // Tên gợi nhớ (VD: "Phone-01")
	Status     string        `bson:"status" json:"status"`       // Trạng thái: "IDLE", "WORKING", "OFFLINE"
	Battery    int           `bson:"battery" json:"battery"`     // Phần trăm pin
	CurrentApp string        `bson:"current_app" json:"current_app"` // App đang mở (VD: com.facebook.katana)
	LastSeen   time.Time     `bson:"last_seen" json:"last_seen"` // Lần cuối gửi báo cáo lên server
	CreatedAt  time.Time     `bson:"created_at" json:"created_at"`
}

// HeartbeatRequest là gói dữ liệu điện thoại gửi lên để báo cáo
type HeartbeatRequest struct {
	DeviceID   string `json:"device_id" binding:"required" example:"claw-uuid-1234"`
	Name       string `json:"name" example:"Samsung S20 - Claw 1"`
	Status     string `json:"status" binding:"required" example:"IDLE"`
	Battery    int    `json:"battery" example:"85"`
	CurrentApp string `json:"current_app" example:"com.android.launcher"`
}