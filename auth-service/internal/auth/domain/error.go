package domain

import "errors"

var (
	ErrEmailExists            = errors.New("email already exists")
	ErrUsernameExist          = errors.New("username already exists")
	ErrPasswordLength         = errors.New("password must be between 8 - 16 characters")
	ErrPasswordLetter         = errors.New("password must be have a letter")
	ErrPasswordDigit          = errors.New("password must be have a number")
	ErrPasswordSymbol         = errors.New("password must be have a special symbol (ex. @!#$)")
	ErrUsernameGenerateFailed = errors.New("failed to generate a unique username")
)
