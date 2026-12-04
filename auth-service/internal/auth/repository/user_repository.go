package repository

import (
	"errors"

	"github.com/vion-15/nekoblog-app/auth-service/internal/models"
	"gorm.io/gorm"
)

type PostgresUserRepository struct {
	db *gorm.DB
}

func (r *PostgresUserRepository) Create(user models.User) error {
	return nil
}

func (r *PostgresUserRepository) CheckEmail(email string) error {

	var user models.User

	result := r.db.Where("email = ?", email).Take(&user)

	if result.Error == nil {
		return errors.New("Email already exists")
	}

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil
	}

	return result.Error
}
