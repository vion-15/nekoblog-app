package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/vion-15/nekoblog-app/auth-service/internal/auth/handlers"
	"github.com/vion-15/nekoblog-app/auth-service/internal/auth/repository"
	"github.com/vion-15/nekoblog-app/auth-service/internal/auth/routes"
	"github.com/vion-15/nekoblog-app/auth-service/internal/auth/service"
	"github.com/vion-15/nekoblog-app/auth-service/internal/common/database"
	"github.com/vion-15/nekoblog-app/auth-service/internal/common/middleware"
	"golang.org/x/time/rate"
)

func main() {

	errLoad := godotenv.Load("../../.env.development")
	if errLoad != nil {
		log.Fatal("Failed to load .env", errLoad)
	}

	db, errDB := database.ConnectDatabase()
	if errDB != nil {
		log.Fatalf("Failed connect to database: %v", errDB)
	} else {
		println("Database connected successfully")
	}

	logger := middleware.NewLogger()

	userRepo := repository.NewPostgresUserRepository(db.Primary, db.Replica)
	userService := service.NewSignupService(userRepo)
	signupHandler := handlers.NewSignupHandler(userService)

	port := os.Getenv("PORT")

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	limiter := middleware.NewIPRateLimiter(
		rate.Every(12*time.Second),
		5,
	)

	go limiter.StartCleanUp(ctx, 5*time.Minute)

	r := routes.SetupRouter(limiter, signupHandler, logger)

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	serverErr := make(chan error, 1)

	go func() {
		serverErr <- server.ListenAndServe()
	}()

	fmt.Printf("HTTP server running on port: %s\n", port)

	select {
	case err := <-serverErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("HTTP server error: %v", err)
		}
		return

	case <-ctx.Done():
		fmt.Println("Signal Accepted, Shutting down...")
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer shutdownCancel()

	errShutdown := server.Shutdown(shutdownCtx)

	if errShutdown != nil {
		log.Printf("HTTP server shutdown error: %v", errShutdown)

		if err := server.Close(); err != nil {
			log.Printf("HTTP server close error: %v", err)
		}
	}

	errServer := <-serverErr

	if errServer != nil && !errors.Is(errServer, http.ErrServerClosed) {
		log.Printf("HTTP Server error: %v", errServer)
	}

	fmt.Println("Signal Accepted, Application Stopped")
}
