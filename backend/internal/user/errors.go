package user

import "errors"

var (
	// User errors
	ErrUserNotFound     = errors.New("user not found")
	ErrEmailAlreadyUsed = errors.New("email already registered")

	// Login errors
	ErrInvalidCredentials = errors.New("invalid email or password")

	// Refresh token errors
	ErrInvalidRefreshToken = errors.New("invalid refresh token")

	// Request validation errors
	ErrMissingCredentials = errors.New("email and password are required")
	ErrPasswordTooShort   = errors.New("password must be at least 8 characters")
	ErrEmptyRefreshToken  = errors.New("refresh token is required")
)
