package service

import (
	"errors"
	"testing"

	"github.com/vion-15/nekoblog-app/auth-service/internal/auth/domain"
	"github.com/vion-15/nekoblog-app/auth-service/internal/models"
)

type MockUserRepository struct {
	createErr        error
	checkEmailErr    error
	checkUsernameErr error
	createCalled     bool
	createdUser      *models.User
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
		t.Fatalf("expected an error, got nil")
	}

	if !errors.Is(err, domain.ErrEmailExists) {
		t.Fatalf("expected ErrEmailExists, got %v", err)
	}

	if mockRepo.createCalled {
		t.Fatal("expected Create() not to be called")
	}
}
