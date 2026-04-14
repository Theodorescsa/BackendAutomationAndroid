package config

import (
	"context"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// Khai báo biến toàn cục (global) để các package khác có thể gọi DB
var DB *mongo.Database

func ConnectDB() {
	// Lấy chuỗi kết nối từ file .env
	mongoURI := os.Getenv("MONGO_URI")
	dbName := os.Getenv("MONGO_DB_NAME")

	if mongoURI == "" {
		log.Fatal("Lỗi: Chưa cấu hình MONGO_URI trong file .env")
	}

	// Cấu hình client với timeout 10 giây
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOptions := options.Client().ApplyURI(mongoURI)
	client, err := mongo.Connect(clientOptions)
	if err != nil {
		log.Fatalf("Lỗi kết nối MongoDB: %v", err)
	}

	// Ping thử để kiểm tra kết nối thực sự
	err = client.Ping(ctx, nil)
	if err != nil {
		log.Fatalf("Không thể ping tới MongoDB: %v", err)
	}

	log.Println("✅ Đã kết nối thành công tới MongoDB!")

	// Gán vào biến global DB
	DB = client.Database(dbName)
}

// Hàm hỗ trợ lấy Collection nhanh
func GetCollection(collectionName string) *mongo.Collection {
	return DB.Collection(collectionName)
}