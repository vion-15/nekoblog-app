package repository

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/vion-15/nekoblog-app/auth-service/internal/auth/domain"
	"github.com/vion-15/nekoblog-app/auth-service/internal/models"
	"gorm.io/gorm"
)

type PostgresUserRepository struct {
	primary *gorm.DB
	replica *gorm.DB
}

func NewPostgresUserRepository(
	primary *gorm.DB,
	replica *gorm.DB,
) *PostgresUserRepository {
	return &PostgresUserRepository{
		primary: primary,
		replica: replica,
	}
}

func (r *PostgresUserRepository) Create(user *models.User) error {

	var pgError *pgconn.PgError

	result := r.primary.Create(user)

	if result.Error != nil {
		if errors.As(result.Error, &pgError) {
			if pgError.Code == "23505" {
				switch pgError.ConstraintName {
				case "uidx_users_username":
					return domain.ErrUsernameExist
				case "uidx_users_email":
					return domain.ErrEmailExists
				}
			}
		}
		return result.Error
	}

	return nil
}

func (r *PostgresUserRepository) CheckEmail(email string) error {

	var user models.User

	result := r.primary.Where("email = ?", email).Take(&user)

	if result.Error == nil {
		return domain.ErrEmailExists
	}

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil
	}

	return result.Error
}

func (r *PostgresUserRepository) CheckUsername(username string) error {
	var user models.User

	result := r.primary.Where("username = ?", username).Take(&user)

	if result.Error == nil {
		return domain.ErrUsernameExist
	}

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil
	}

	return result.Error
}
