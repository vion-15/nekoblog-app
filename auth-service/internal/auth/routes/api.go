package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/vion-15/nekoblog-app/auth-service/internal/auth/handlers"
	"github.com/vion-15/nekoblog-app/auth-service/internal/common/middleware"
)

func SetupRouter(limiter *middleware.IPRateLimiter, signupHandler *handlers.SignupHandler) *gin.Engine {

	r := gin.New()

	// Konfigurasi Request ID
	r.Use(middleware.ConfigRequestID())

	// Konfigurasi Logger
	r.Use(middleware.ConfigLogger())

	// Middelware Recovery bawaan Gin
	r.Use(gin.Recovery())

	// Konfigurasi CORS
	r.Use(middleware.ConfigCORS())

	// Konfigurasi RateLimiter
	r.Use(middleware.ConfigRateLimiter(limiter))

	api := r.Group("/api")
	{
		api.Group("/auth")
		{
			api.POST("/signup", signupHandler.Signup)
		}
	}

	return r
}

// middleware:
// logging, recovery, CORS, request ID, rate limiting (Token Bucket)
