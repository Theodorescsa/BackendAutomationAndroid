package controllers

import (
	"context"
	"net/http"
	"time"

	"droidclaw/droidclaw-api/config"
	"droidclaw/droidclaw-api/models"
	"droidclaw/droidclaw-api/utils"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// Register godoc
// @Summary Đăng ký User mới
// @Description Tạo tài khoản admin hoặc thiết bị mới
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body models.AuthRequest true "Thông tin đăng ký"
// @Success 201 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /register [post]
func Register(c *gin.Context) {
	var req models.AuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dữ liệu không hợp lệ hoặc thiếu email/password"})
		return
	}

	collection := config.GetCollection("users")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 1. Kiểm tra email đã tồn tại chưa
	var existingUser models.User
	err := collection.FindOne(ctx, bson.M{"email": req.Email}).Decode(&existingUser)
	if err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Email này đã được sử dụng"})
		return
	}

	// 2. Mã hóa mật khẩu
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Lỗi hệ thống khi xử lý mật khẩu"})
		return
	}

	// 3. Lưu vào database
	newUser := models.User{
		ID:       bson.NewObjectID(),
		Email:    req.Email,
		Password: hashedPassword,
	}

	_, err = collection.InsertOne(ctx, newUser)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể lưu user vào database"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Đăng ký thành công!"})
}

// Login godoc
// @Summary Đăng nhập
// @Description Xác thực và lấy JWT Token
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body models.AuthRequest true "Thông tin đăng nhập"
// @Success 200 {object} models.TokenResponse
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /login [post]
func Login(c *gin.Context) {
	var req models.AuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dữ liệu không hợp lệ"})
		return
	}

	collection := config.GetCollection("users")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 1. Tìm user theo email
	var user models.User
	err := collection.FindOne(ctx, bson.M{"email": req.Email}).Decode(&user)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Sai email hoặc mật khẩu"})
		return
	}

	// 2. So sánh mật khẩu
	if !utils.CheckPasswordHash(req.Password, user.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Sai email hoặc mật khẩu"})
		return
	}

	// 3. Tạo JWT Token
	token, err := utils.GenerateToken(user.ID.Hex())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể tạo token"})
		return
	}

	// 4. Trả token về cho client
	c.JSON(http.StatusOK, models.TokenResponse{Token: token})
}