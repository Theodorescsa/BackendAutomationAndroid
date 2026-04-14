package controllers

import (
	"context"
	"net/http"
	"time"

	"droidclaw/droidclaw-api/config"
	"droidclaw/droidclaw-api/models"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// Heartbeat godoc
// @Summary Điện thoại báo cáo trạng thái
// @Description Các con Claw gọi API này để cập nhật pin, trạng thái rảnh/bận
// @Tags Devices
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body models.HeartbeatRequest true "Thông tin trạng thái"
// @Success 200 {object} map[string]string
// @Router /devices/heartbeat [post]
func Heartbeat(c *gin.Context) {
	var req models.HeartbeatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dữ liệu báo cáo không hợp lệ"})
		return
	}

	collection := config.GetCollection("devices")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Thiết lập tùy chọn "Upsert": Có thì Cập nhật, Chưa có thì Thêm mới
	opts := options.UpdateOne().SetUpsert(true)

	// Tìm thiết bị theo DeviceID
	filter := bson.M{"device_id": req.DeviceID}

	// Dữ liệu cần cập nhật
	update := bson.M{
		"$set": bson.M{
			"name":        req.Name,
			"status":      req.Status,
			"battery":     req.Battery,
			"current_app": req.CurrentApp,
			"last_seen":   time.Now(),
		},
		"$setOnInsert": bson.M{
			"created_at": time.Now(), // Chỉ set ngày tạo nếu là thiết bị mới
		},
	}

	_, err := collection.UpdateOne(ctx, filter, update, opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Lỗi khi lưu trạng thái thiết bị"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Đã ghi nhận trạng thái"})
}
