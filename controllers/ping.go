package controllers

import "github.com/gin-gonic/gin"

// Ping godoc
// @Summary Kiểm tra trạng thái Server
// @Description Trả về phản hồi pong nếu server đang hoạt động bình thường
// @Tags System
// @Produce json
// @Success 200 {object} map[string]string
// @Router /ping [get]
func Ping(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "Hệ thống Droidclaw đã sẵn sàng!",
		"status":  "success",
	})
}
