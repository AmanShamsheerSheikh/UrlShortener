package user

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/AmanShamsheerSheikh/UrlShortener/internal/auth"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	repo       Repository
	jwtService *auth.JWTService
}

func NewService(repo Repository, jwtService *auth.JWTService) *Service {
	return &Service{
		repo:       repo,
		jwtService: jwtService,
	}
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func (s *Service) Register(
	ctx context.Context,
	req RegisterRequest,
) (*User, error) {

	req.Email = normalizeEmail(req.Email)

	if req.Email == "" || req.Password == "" {
		return nil, ErrMissingCredentials
	}

	if len(req.Password) < 8 {
		return nil, ErrPasswordTooShort
	}

	if len([]byte(req.Password)) > 72 {
		return nil, ErrPasswordTooLong
	}

	_, err := s.repo.GetByEmail(ctx, req.Email)

	if err == nil {
		return nil, ErrEmailAlreadyUsed
	}

	// ErrUserNotFound means the email is free to register.
	if !errors.Is(err, ErrUserNotFound) {
		return nil, err
	}

	hashPassword, err := bcrypt.GenerateFromPassword(
		[]byte(req.Password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return nil, err
	}

	newUser := &User{
		Email:        req.Email,
		PasswordHash: string(hashPassword),
	}

	err = s.repo.Create(ctx, newUser)

	if err != nil {
		return nil, err
	}

	return newUser, nil
}

func (s *Service) generateRefreshToken(ctx context.Context, userId int64) (string, error) {
	refreshToken, refreshHash, err := s.jwtService.GenerateRefreshToken()

	if err != nil {
		return "", err
	}

	weeklyExpiry := time.Now().UTC().AddDate(0, 0, 7)

	err = s.repo.StoreRefreshToken(ctx, refreshHash, userId, weeklyExpiry)

	if err != nil {
		return "", err
	}

	return refreshToken, nil
}

func (s *Service) Login(
	ctx context.Context,
	req LoginRequest,
) (string, string, error) {

	if strings.TrimSpace(req.Email) == "" {
		return "", "", ErrInvalidCredentials
	}

	if req.Password == "" {
		return "", "", ErrInvalidCredentials
	}

	if len([]byte(req.Password)) > 72 {
		return "", "", ErrInvalidCredentials
	}

	req.Email = normalizeEmail(req.Email)

	existinguser, err := s.repo.GetByEmail(ctx, req.Email)

	if err != nil {
		// Don't reveal whether the email is registered.
		if errors.Is(err, ErrUserNotFound) {
			return "", "", ErrInvalidCredentials
		}
		return "", "", err
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(existinguser.PasswordHash),
		[]byte(req.Password),
	)

	if err != nil {
		return "", "", ErrInvalidCredentials
	}

	jwtToken, err := s.jwtService.GenerateAccessToken(existinguser.ID)

	if err != nil {
		return "", "", err
	}

	refreshToken, err := s.generateRefreshToken(ctx, existinguser.ID)

	if err != nil {
		return "", "", err
	}

	return jwtToken, refreshToken, nil
}

func (s *Service) RefreshAuthToken(
	ctx context.Context,
	req RefreshTokenRequest,
) (string, string, error) {

	if strings.TrimSpace(req.RefreshToken) == "" {
		return "", "", ErrEmptyRefreshToken
	}

	refreshHash := sha256.Sum256([]byte(req.RefreshToken))
	refreshHashString := hex.EncodeToString(refreshHash[:])

	userId, expires_at, revoked_at, err := s.repo.ValidateRefreshToken(ctx, refreshHashString)

	if err != nil {
		return "", "", err
	}

	if revoked_at != nil || !time.Now().Before(expires_at) {
		return "", "", ErrInvalidRefreshToken
	}

	newRefreshToken, newRefreshHash, err := s.jwtService.GenerateRefreshToken()

	if err != nil {
		return "", "", err
	}

	jwtToken, err := s.jwtService.GenerateAccessToken(userId)

	if err != nil {
		return "", "", err
	}

	err = s.repo.RotateRefreshToken(ctx, refreshHashString, newRefreshHash, time.Now().UTC().AddDate(0, 0, 7))

	if err != nil {
		return "", "", err
	}

	return jwtToken, newRefreshToken, nil
}

func (s *Service) Logout(
	ctx context.Context,
	req LogoutRequest,
) error {

	if strings.TrimSpace(req.RefreshToken) == "" {
		return ErrEmptyRefreshToken
	}

	refreshHash := sha256.Sum256([]byte(req.RefreshToken))
	refreshHashString := hex.EncodeToString(refreshHash[:])

	err := s.repo.InValidateRefreshToken(ctx, refreshHashString)

	return err
}
