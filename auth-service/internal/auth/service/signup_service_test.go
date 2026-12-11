package service

import (
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/vion-15/nekoblog-app/auth-service/internal/auth/domain"
	"github.com/vion-15/nekoblog-app/auth-service/internal/models"
)

type MockUserRepository struct {
	createErr           error
	checkEmailErr       error
	checkUsernameErr    error
	createCalled        bool
	createdUser         *models.User
	checkPasswordLength error
	checkPasswordLetter error
	checkPasswordSymbol error
	checkPasswordDigit  error
}

func (m *MockUserRepository) Create(user *models.User) error {
	m.createCalled = true
	m.createdUser = user
	return m.createErr
}

func (m *MockUserRepository) CheckEmail(email string) error {
	return m.checkEmailErr
}

func (m *MockUserRepository) CheckUsername(username string) error {
	return m.checkUsernameErr
}

func TestSignup(t *testing.T) {
	mockRepo := &MockUserRepository{
		createErr:        nil,
		checkEmailErr:    nil,
		checkUsernameErr: nil,
	}

	signupService := NewSignupService(mockRepo)

	input := SignupInput{
		Email:    "test@gmail.com",
		Password: "Test123@",
	}

	err := signupService.Signup(input)

	if !mockRepo.createCalled {
		t.Error("expected Create() to be called")
	}

	if mockRepo.createdUser == nil {
		t.Fatal("expected created user to be non-nil")
	}

	if mockRepo.createdUser.Email != input.Email {
		t.Fatalf("expected email %s, got %s", input.Email, mockRepo.createdUser.Email)
	}

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestSignup_EmailAlreadyExists(t *testing.T) {
	mockRepo := &MockUserRepository{
		checkEmailErr: domain.ErrEmailExists,
	}

	signupService := NewSignupService(mockRepo)

	input := SignupInput{
		Email:    "test@gmail.com",
		Password: "Test123@",
	}

	err := signupService.Signup(input)

	if err == nil {
		t.Fatal("expected an error, got nil")
	}

	if !errors.Is(err, domain.ErrEmailExists) {
		t.Fatalf("expected ErrEmailExists, got %v", err)
	}

	if mockRepo.createCalled {
		t.Fatal("expected Create() not to be called")
	}
}

func TestSignup_ValidatePassword(t *testing.T) {

	// table-driver test
	tests := []struct {
		name        string
		password    string
		expected    error
		expectedErr bool
	}{
		{
			name:        "valid password",
			password:    "Test123@",
			expected:    nil,
			expectedErr: false,
		},
		{
			name:        "invalid length",
			password:    "Test12@",
			expected:    domain.ErrPasswordLength,
			expectedErr: true,
		},
		{
			name:        "invalid length",
			password:    "Test1234567890as@",
			expected:    domain.ErrPasswordLength,
			expectedErr: true,
		},
		{
			name:        "invalid letter",
			password:    "1234567@",
			expected:    domain.ErrPasswordLetter,
			expectedErr: true,
		},
		{
			name:        "invalid digit",
			password:    "Testtes@",
			expected:    domain.ErrPasswordDigit,
			expectedErr: true,
		},
		{
			name:        "invalid symbol",
			password:    "Test1234",
			expected:    domain.ErrPasswordSymbol,
			expectedErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePassword(tt.password)

			if (err != nil) != tt.expectedErr {
				t.Fatalf("expected error: %v, got: %v", tt.expectedErr, err)
			}

			if tt.expectedErr && !errors.Is(err, tt.expected) {
				t.Fatalf("unexpected error: got %v, want %v", err, tt.expected)
			}
		})
	}
}

func TestSignup_GenerateUsername(t *testing.T) {
	username, errUsername := GenerateUsername()

	if errUsername != nil {
		t.Fatalf("failed to generate username: %v", errUsername)
	}

	numberPrefix := strings.TrimPrefix(username, "user-")

	_, errNumber := strconv.Atoi(numberPrefix)

	if !strings.HasPrefix(username, "user-") {
		t.Fatal("expected has user- prefix")
	}

	if errNumber != nil {
		t.Fatalf("unexpected error, got: %v", errNumber)
	}
}
