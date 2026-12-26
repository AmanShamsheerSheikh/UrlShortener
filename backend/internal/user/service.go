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

func (s *Service) Register(
	ctx context.Context,
	req RegisterRequest,
) (*User, error) {

	req.Email = strings.TrimSpace(req.Email)

	if req.Email == "" || req.Password == "" {
		return nil, errors.New("Email and Password are required")
	}

	if len(req.Password) < 8 {
		return nil, errors.New("password must atleast be 8 characters")
	}

	existinguser, err := s.repo.GetByEmail(ctx, req.Email)

	if err != nil {
		return nil, err
	}

	if existinguser != nil {
		return nil, errors.New("email already registered")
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

	err = s.repo.Create(ctx, *newUser)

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

	existinguser, err := s.repo.GetByEmail(ctx, req.Email)

	if err != nil {
		return "", "", err
	}

	if existinguser == nil {
		return "", "", errors.New("Invalid Credentials")
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(existinguser.PasswordHash),
		[]byte(req.Password),
	)

	if err != nil {
		return "", "", errors.New("Invalid Credentials")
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

	refreshHash := sha256.Sum256([]byte(req.RefreshToken))
	refreshHashString := hex.EncodeToString(refreshHash[:])

	userId, expires_at, revoked_at, err := s.repo.ValidateRefreshToken(ctx, refreshHashString)

	if err != nil {
		return "", "", err
	}

	var refreshToken string

	if revoked_at != nil || time.Now().After(expires_at) {
		refreshToken, err = s.generateRefreshToken(ctx, userId)
	}

	jwtToken, err := s.jwtService.GenerateAccessToken(userId)

	if err != nil {
		return "", "", err
	}

	return jwtToken, refreshToken, nil
}

func (s *Service) Logout(
	ctx context.Context,
	req LogoutRequest,
) error {

	refreshHash := sha256.Sum256([]byte(req.RefreshToken))
	refreshHashString := hex.EncodeToString(refreshHash[:])

	err := s.repo.InValidateRefreshToken(ctx, refreshHashString)

	return err
}
