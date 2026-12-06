package handlers

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/vion-15/nekoblog-app/auth-service/internal/auth/domain"
	"github.com/vion-15/nekoblog-app/auth-service/internal/auth/service"
)

type SignupRequestDTO struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type APIResponseDTO struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type SignupHandler struct {
	service *service.SignupService
}

func NewSignupHandler(
	service *service.SignupService,
) *SignupHandler {
	return &SignupHandler{
		service: service,
	}
}

func (s *SignupHandler) Signup(c *gin.Context) {
	var input SignupRequestDTO

	if err := c.ShouldBindJSON(&input); err != nil {

		response := &APIResponseDTO{
			Code:    http.StatusBadRequest,
			Message: "invalid request body",
		}

		c.JSON(http.StatusBadRequest, response)
		return
	}

	email := strings.ToLower(strings.TrimSpace(input.Email))
	password := input.Password

	request := service.SignupInput{
		Email:    email,
		Password: password,
	}

	err := s.service.Signup(request)

	if err != nil {
		if errors.Is(err, domain.ErrEmailExists) {
			response := &APIResponseDTO{
				Code:    http.StatusConflict,
				Message: "email already exists",
			}
			c.JSON(http.StatusConflict, response)
			return
		} else if errors.Is(err, domain.ErrPasswordLength) {
			response := &APIResponseDTO{
				Code:    http.StatusBadRequest,
				Message: "password must be between 8 - 16 characters",
			}
			c.JSON(http.StatusBadRequest, response)
			return
		} else if errors.Is(err, domain.ErrPasswordLetter) {
			response := &APIResponseDTO{
				Code:    http.StatusBadRequest,
				Message: "password must contain a letter",
			}
			c.JSON(http.StatusBadRequest, response)
			return
		} else if errors.Is(err, domain.ErrPasswordDigit) {
			response := &APIResponseDTO{
				Code:    http.StatusBadRequest,
				Message: "password must contain a digit",
			}
			c.JSON(http.StatusBadRequest, response)
			return
		} else if errors.Is(err, domain.ErrPasswordSymbol) {
			response := &APIResponseDTO{
				Code:    http.StatusBadRequest,
				Message: "password must contain a special symbol (e.g. @, #, $, %)",
			}
			c.JSON(http.StatusBadRequest, response)
			return
		} else {
			response := &APIResponseDTO{
				Code:    http.StatusInternalServerError,
				Message: "internal server error",
			}
			c.JSON(http.StatusInternalServerError, response)
			return
		}
	}

	response := &APIResponseDTO{
		Code:    http.StatusCreated,
		Message: "user created successfully",
	}

	c.JSON(http.StatusCreated, response)
}
