package models

import "go.mongodb.org/mongo-driver/v2/bson"

// User định nghĩa cấu trúc lưu trong MongoDB
type User struct {
	ID       bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Email    string        `bson:"email" json:"email"`
	Password string        `bson:"password" json:"-"` // Dấu "-" giúp ẩn field này khi trả về JSON
}

// AuthRequest dùng chung cho cả Login và Register (để Swagger hiển thị đẹp)
type AuthRequest struct {
	Email    string `json:"email" binding:"required,email" example:"admin@droidclaw.local"`
	Password string `json:"password" binding:"required,min=6" example:"admin123"`
}

// TokenResponse định nghĩa kết quả trả về khi login thành công
type TokenResponse struct {
	Token string `json:"token" example:"eyJhbGciOiJIUzI1NiIs..."`
}
