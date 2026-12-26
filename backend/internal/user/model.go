package user

import "time"

type User struct {
	ID           int64
	Email        string
	PasswordHash string `json:"-"`
	CreatedAt    time.Time
}

type RefreshToken struct {
}

type RegisterRequest struct {
	Email    string
	Password string
}

type LoginRequest struct {
	Email    string
	Password string
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type LogoutRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type AuthResponse struct {
	User  User
	Token string
}
