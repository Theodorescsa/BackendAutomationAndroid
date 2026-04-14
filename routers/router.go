package routers

import (
	"droidclaw/droidclaw-api/controllers"
	"droidclaw/droidclaw-api/middlewares"
	_ "droidclaw/droidclaw-api/docs" // Import docs để Swagger hoạt động
	
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	// 1. Route cho giao diện Swagger
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 2. Nhóm các API v1
	v1 := r.Group("/api/v1")
	{
		// Trỏ đường dẫn /ping tới hàm Ping trong thư mục controllers
		v1.GET("/ping", controllers.Ping)

		v1.POST("/register", controllers.Register)
		v1.POST("/login", controllers.Login)

		// ---------------------------------------------------
		// NHÓM API CẦN BẢO MẬT (Phải có Token mới được vào)
		// ---------------------------------------------------
		protected := v1.Group("/")
		protected.Use(middlewares.RequireAuth()) 
		{
			protected.POST("/devices/heartbeat", controllers.Heartbeat)
		}
	}

	return r
}
