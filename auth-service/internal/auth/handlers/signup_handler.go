package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/vion-15/nekoblog-app/auth-service/internal/auth/service"
)

type SignupRequestDTO struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func SignupHandler(c *gin.Context) {
	var input SignupRequestDTO

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid Request Body",
		})
		return
	}

	email := strings.ToLower(strings.TrimSpace(input.Email))
	password := input.Password

	signupService := &service.SignupService{}

	request := service.SignupInput{
		Email:    email,
		Password: password,
	}

	err := signupService.Signup(request)

	if err != nil {
		// handler error dari service
		return
	}

	c.JSON(http.StatusCreated, "Message")

}
