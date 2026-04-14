package main

import (
	"log"
	"os"

	"droidclaw/droidclaw-api/config"
	"droidclaw/droidclaw-api/routers" // Import package routers của bạn

	"github.com/joho/godotenv"
)

// @title Droidclaw API
// @version 1.0
// @description Đây là server trung tâm quản lý thiết bị và điều phối Task cho hệ thống Droidclaw.
// @termsOfService http://swagger.io/terms/

// @contact.name Admin Droidclaw
// @contact.email admin@droidclaw.local

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8082
// @BasePath /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Nhập token theo định dạng: Bearer <token>
func main() {
	// 1. Load file .env
	err := godotenv.Load()
	if err != nil {
		log.Println("Cảnh báo: Không tìm thấy file .env")
	}

	// 2. Kết nối MongoDB
	config.ConnectDB()

	// 3. Khởi tạo Router (gọi hàm từ thư mục routers)
	r := routers.SetupRouter()

	// 4. Chạy Server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8082"
	}

	log.Printf("🚀 Server đang chạy tại http://localhost:%s\n", port)
	log.Printf("📚 Tài liệu Swagger: http://localhost:%s/swagger/index.html\n", port)

	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Lỗi khi chạy server: %v", err)
	}
}
