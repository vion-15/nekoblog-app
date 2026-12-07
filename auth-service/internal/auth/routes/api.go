package routes

import (
	"log/slog"

	"github.com/gin-gonic/gin"
	"github.com/vion-15/nekoblog-app/auth-service/internal/auth/handlers"
	"github.com/vion-15/nekoblog-app/auth-service/internal/common/middleware"
)

func SetupRouter(
	limiter *middleware.IPRateLimiter,
	signupHandler *handlers.SignupHandler,
	logger *slog.Logger,
) *gin.Engine {

	r := gin.New()

	// Konfigurasi Request ID
	r.Use(middleware.ConfigRequestID())

	// Konfigurasi Logger
	r.Use(middleware.ConfigLogger(logger))

	// Middelware Recovery bawaan Gin
	r.Use(gin.Recovery())

	// Konfigurasi CORS
	r.Use(middleware.ConfigCORS())

	api := r.Group("/api")
	{
		auth := api.Group("/auth")
		auth.Use(middleware.ConfigRateLimiter(limiter))
		{
			auth.POST("/signup", signupHandler.Signup)
		}
	}

	return r
}

// middleware:
// logging, recovery, CORS, request ID, rate limiting (Token Bucket)
