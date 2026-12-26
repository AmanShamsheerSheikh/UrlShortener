package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTService struct {
	Secret []byte
	Issuer string
}

func NewJWTService(secret []byte, issuer string) *JWTService {
	return &JWTService{
		Secret: secret,
		Issuer: issuer,
	}
}

func (j *JWTService) GenerateAccessToken(userId int64) (string, error) {
	now := time.Now()

	claims := jwt.RegisteredClaims{
		Subject:   strconv.FormatInt(userId, 10),
		Issuer:    j.Issuer,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(15 * time.Minute)),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(j.Secret)
}

func (j *JWTService) GenerateRefreshToken() (string, string, error) {

	bytes := make([]byte, 32)

	_, err := rand.Read(bytes)

	if err != nil {
		return "", "", err
	}

	refreshToken := base64.RawURLEncoding.EncodeToString((bytes))
	refreshHash := sha256.Sum256([]byte(refreshToken))
	refreshHashString := hex.EncodeToString(refreshHash[:])

	return refreshToken, refreshHashString, nil
}

func (j *JWTService) ValidateAccessToken(tokenString string) (int64, error) {

	claims := &jwt.RegisteredClaims{}

	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(t *jwt.Token) (any, error) {
			return j.Secret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
		jwt.WithIssuer(j.Issuer),
	)

	if err != nil {
		switch {
		case errors.Is(err, jwt.ErrTokenExpired):
			return 0, ErrExpiredJWT
		case errors.Is(err, jwt.ErrTokenInvalidIssuer):
			return 0, ErrInvalidJWTIssuer
		default:
			return 0, ErrInvalidJWT
		}
	}

	if !token.Valid {
		return 0, ErrInvalidJWT
	}

	userID, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil || userID <= 0 {
		return 0, ErrInvalidJWT
	}

	return userID, nil
}
