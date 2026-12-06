package service

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"unicode"
	"unicode/utf8"

	"github.com/vion-15/nekoblog-app/auth-service/internal/auth/domain"
	"github.com/vion-15/nekoblog-app/auth-service/internal/models"
	"golang.org/x/crypto/bcrypt"
)

type SignupInput struct {
	Email    string
	Password string
}

type SignupService struct {
	repo UserRepository
}

func NewSignupService(
	repo UserRepository,
) *SignupService {
	return &SignupService{
		repo: repo,
	}
}

func (s *SignupService) Signup(input SignupInput) error {
	email := input.Email
	password := input.Password

	errEmail := s.repo.CheckEmail(email)

	if errEmail != nil {
		return errEmail
	}

	errPassword := ValidatePassword(password)

	if errPassword != nil {
		return errPassword
	}

	hashPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	var username = ""

	for i := 0; i < 5; i++ {
		usernameRaw, errGenerate := GenerateUsername()

		if errGenerate != nil {
			return errGenerate
		}

		errCheck := s.repo.CheckUsername(usernameRaw)

		if errCheck == nil {
			username = usernameRaw
		}

		if errCheck != nil {
			if errors.Is(errCheck, domain.ErrUsernameExist) {
				continue
			}
			return errCheck
		}

		data := &models.User{
			Username:     username,
			Email:        email,
			PasswordHash: string(hashPassword),
			Image:        "",
			IsActive:     true,
		}

		errCreate := s.repo.Create(data)

		if errCreate != nil {
			if errors.Is(errCreate, domain.ErrUsernameExist) {
				continue
			} else if errors.Is(errCreate, domain.ErrEmailExists) {
				return errCreate
			}
			return errCreate
		}
		return nil
	}
	return domain.ErrUsernameGenerateFailed
}

func ValidatePassword(p string) error {
	length := utf8.RuneCountInString(p)

	if length < 8 || length > 16 {
		return domain.ErrPasswordLength
	}

	hasLetter := false
	hasNumber := false
	hasSymbol := false

	for _, char := range p {
		if unicode.IsLetter(char) {
			hasLetter = true
		}

		if unicode.IsDigit(char) {
			hasNumber = true
		}

		if unicode.IsSymbol(char) || unicode.IsPunct(char) {
			hasSymbol = true
		}
	}

	if !hasLetter {
		return domain.ErrPasswordLetter
	}

	if !hasNumber {
		return domain.ErrPasswordDigit
	}

	if !hasSymbol {
		return domain.ErrPasswordSymbol
	}

	return nil
}

func GenerateUsername() (string, error) {
	digitRandom, err := rand.Int(rand.Reader, big.NewInt(1000000))

	if err != nil {
		return "", fmt.Errorf("can't provide random number for username: %w", err)
	}

	username := "user-" + digitRandom.String()

	return username, nil
}
