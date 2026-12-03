package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/vion-15/nekoblog-app/auth-service/internal/common/middleware"
)

func SetupRouter() *gin.Engine {

	r := gin.New()

	// Konfigurasi Request ID
	r.Use(middleware.ConfigRequestID())

	// Konfigurasi Logger
	r.Use(middleware.ConfigLogger())

	// Middelware Recovery bawaan Gin
	r.Use(gin.Recovery())

	// Konfigurasi CORS
	r.Use(middleware.ConfigCORS())

	// api := r.Group("/api")
	// {
	// 	auth := api.Group("/auth")
	// 	{
	// auth.POST("/signup", "diisi handler atau langsung controllers")
	// 	}
	// }

	return r
}

// middleware:
// logging, recovery, CORS, request ID,
