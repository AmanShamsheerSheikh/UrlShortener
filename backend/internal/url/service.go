package url

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
	}
}

var hostnameRegex = regexp.MustCompile(
	`^[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?$`,
)

func isValidHostname(host string) bool {
	host = strings.TrimSuffix(host, ".")

	if host == "" || len(host) > 253 {
		return false
	}

	if net.ParseIP(host) != nil {
		return true
	}

	labels := strings.Split(host, ".")

	for _, label := range labels {
		if !hostnameRegex.MatchString(label) {
			return false
		}
	}

	return true
}

func (s *Service) validateUrl(longUrl string) error {

	if strings.TrimSpace(longUrl) == "" {
		return ErrInvalidURL
	}

	u, err := url.ParseRequestURI(longUrl)

	if err != nil {
		return ErrInvalidURL
	}

	scheme := strings.ToLower(u.Scheme)

	if scheme != "http" && scheme != "https" {
		return ErrInvalidScheme
	}

	if !isValidHostname(u.Hostname()) {
		return ErrInvalidHostName
	}

	if u.User != nil {
		return ErrUserInfoNotAllowed
	}

	urlBase, exists := os.LookupEnv("BASE_URL")
	if !exists || urlBase == "" {
		return errors.New("BASE_URL is required")
	}

	baseURL, err := url.ParseRequestURI(urlBase)

	if err != nil {
		return fmt.Errorf("parse BASE_URL: %w", err)
	}

	host := strings.TrimSuffix(u.Hostname(), ".")
	baseHost := strings.TrimSuffix(baseURL.Hostname(), ".")

	if strings.EqualFold(host, baseHost) {
		return ErrSelfReference
	}

	return nil
}

func EncodeBase62(n uint64) string {

	const alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

	if n == 0 {
		return "0"
	}

	var buf [11]byte // enough for any uint64
	i := len(buf)

	for n > 0 {
		i--
		buf[i] = alphabet[n%62]
		n /= 62
	}

	return string(buf[i:])
}

func normalizeURL(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", ErrInvalidURL
	}

	u.Scheme = strings.ToLower(u.Scheme)

	hostname := strings.ToLower(
		strings.TrimSuffix(u.Hostname(), "."),
	)

	port := u.Port()

	// Remove default ports.
	if (u.Scheme == "http" && port == "80") ||
		(u.Scheme == "https" && port == "443") {
		port = ""
	}

	// Reconstruct host correctly, including IPv6.
	if strings.Contains(hostname, ":") {
		if port != "" {
			u.Host = net.JoinHostPort(hostname, port)
		} else {
			u.Host = "[" + hostname + "]"
		}
	} else if port != "" {
		u.Host = net.JoinHostPort(hostname, port)
	} else {
		u.Host = hostname
	}

	// Remove fragments.
	u.Fragment = ""
	u.RawFragment = ""

	// An empty path and "/" represent the same root resource.
	if u.Path == "" {
		u.Path = "/"
	}

	return u.String(), nil
}

func (s *Service) CreateShortCode(
	ctx context.Context,
	req UrlCreationRequest,
	userId int64,
) (string, error) {

	err := s.validateUrl(req.Longurl)

	if err != nil {
		return "", err
	}

	req.Longurl, err = normalizeURL(req.Longurl)

	if err != nil {
		return "", err
	}

	exists, err := s.repo.LongURLPresent(
		ctx,
		userId,
		req.Longurl,
	)

	if err != nil {
		return "", fmt.Errorf("check existing URL: %w", err)
	}

	if exists {
		return "", ErrURLAlreadyExists
	}

	nextId, err := s.repo.GetNextId(ctx)

	if err != nil {
		return "", err
	}

	shortCode := EncodeBase62(uint64(nextId))

	err = s.repo.StoreShortCode(ctx, nextId, userId, req.Longurl, shortCode)

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) &&
			pgErr.Code == "23505" &&
			pgErr.ConstraintName == "urls_user_id_long_url_key" {
			return "", ErrURLAlreadyExists
		}

		return "", err
	}

	return shortCode, nil
}

func (s *Service) FetchUserUrls(
	ctx context.Context,
	userId int64,
) ([]UrlFetchResponse, error) {

	urls, err := s.repo.Fetchurls(ctx, userId)

	if err != nil {
		return nil, err
	}

	return urls, nil
}

func (s *Service) FetchLongUrl(
	ctx context.Context,
	shortCode string,
) (string, error) {

	longUrl, err := s.repo.FetchLongUrl(ctx, shortCode)

	if err != nil {
		return "", err
	}

	return longUrl, nil
}

func (s *Service) DeleteUrl(
	ctx context.Context,
	userId int64,
	shortCode string,
) error {

	err := s.repo.DeleteUrl(ctx, userId, shortCode)

	if err != nil {
		return err
	}

	return nil
}
