package service

import (
	"errors"
	"unicode"
	"unicode/utf8"
)

type SignupInput struct {
	Email    string
	Password string
}

type SignupService struct {
	repo UserRepository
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

	return nil

}

func ValidatePassword(p string) error {
	length := utf8.RuneCountInString(p)

	if length < 8 || length > 16 {
		return errors.New("Password must be between 8 and 16 characters")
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
		return errors.New("Password don't have any letter")
	}

	if !hasNumber {
		return errors.New("Password don't have any number")
	}

	if !hasSymbol {
		return errors.New("Password don't have any special symbol")
	}

	return nil
}
