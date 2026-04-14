package middlewares

import (
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. Lấy header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Không tìm thấy token"})
			c.Abort()
			return
		}

		// 2. Tách chuỗi cẩn thận để tránh Panic (Lỗi Out of Range)
		parts := strings.Split(authHeader, "Bearer ")
		if len(parts) != 2 {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Định dạng token không hợp lệ"})
			c.Abort()
			return
		}

		// Đây là biến tokenString của bạn đã được trích xuất an toàn
		tokenString := parts[1]

		// 3. Đọc Secret Key từ file .env
		secretKey := os.Getenv("JWT_SECRET")

		// 4. Giải mã và kiểm tra tính hợp lệ của Token
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			// Kiểm tra thuật toán mã hóa xem có đúng là HMAC không
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("Thuật toán mã hóa không hợp lệ: %v", token.Header["alg"])
			}
			return []byte(secretKey), nil
		})

		// Nếu giải mã lỗi hoặc token đã hết hạn
		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token không hợp lệ hoặc đã hết hạn"})
			c.Abort()
			return
		}

		// 5. (Nâng cao) Lấy thông tin UserID từ Token và nhét vào Context
		// Việc này giúp các Controller phía sau biết được "Ai" đang gọi API
		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			// Giả sử lúc tạo token bạn lưu ID ở field "sub" (subject)
			c.Set("userID", claims["sub"])
		}

		// 6. Token xịn, cho phép đi qua khiên bảo vệ
		c.Next()
	}
}
