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
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Không tìm thấy token"})
			c.Abort()
			return
		}

		// --- SỬA LOGIC TÁCH TOKEN Ở ĐÂY ---
		var tokenString string
		if strings.HasPrefix(authHeader, "Bearer ") {
			// Nếu có Bearer thì cắt bỏ 7 ký tự đầu ("Bearer ")
			tokenString = authHeader[7:]
		} else {
			// Nếu không có Bearer (dán trực tiếp token vào Swagger), dùng luôn cả chuỗi
			tokenString = authHeader
		}
		// ---------------------------------

		secretKey := os.Getenv("JWT_SECRET")

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("Thuật toán mã hóa không hợp lệ: %v", token.Header["alg"])
			}
			return []byte(secretKey), nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token không hợp lệ hoặc đã hết hạn"})
			c.Abort()
			return
		}

		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			c.Set("userID", claims["sub"])
		}

		c.Next()
	}
}