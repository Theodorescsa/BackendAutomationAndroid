package utils

import (
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// GenerateToken tạo ra chuỗi JWT có thời hạn 24h
func GenerateToken(userID string) (string, error) {
	secretKey := os.Getenv("JWT_SECRET")

	// Tạo payload (claims)
	claims := jwt.MapClaims{
		"sub": userID,                               // Subject (ID của user)
		"exp": time.Now().Add(time.Hour * 24).Unix(), // Hết hạn sau 24h
		"iat": time.Now().Unix(),                     // Thời gian tạo
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secretKey))
}