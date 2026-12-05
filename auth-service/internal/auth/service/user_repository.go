package service

import "github.com/vion-15/nekoblog-app/auth-service/internal/models"

type UserRepository interface {
	Create(user *models.User) error
	CheckEmail(email string) error
	CheckUsername(username string) error
}
