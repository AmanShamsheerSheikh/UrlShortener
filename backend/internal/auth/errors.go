package auth

import "errors"

var (
	ErrInvalidJWT       = errors.New("invalid JWT")
	ErrExpiredJWT       = errors.New("JWT expired")
	ErrInvalidJWTIssuer = errors.New("invalid JWT issuer")
)
