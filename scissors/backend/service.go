package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"math/big"
	"net/url"
	"strconv"
	"strings"

	"github.com/go-sql-driver/mysql"
)

var ErrInvalidURL = errors.New("invalid URL: must be a valid http or https URL")
var ErrURLNotFound = errors.New("URL does not exist")

const base62Charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

type URLService struct {
	repo URLRepository
}

func NewURLService(repo URLRepository) *URLService {
	return &URLService{repo: repo}
}

func (s *URLService) CreateURL(ctx context.Context, rawURL string) (Shortener, error) {
	cleanURL := strings.TrimSpace(rawURL)
	if err := validateURL(cleanURL); err != nil {
		return Shortener{}, err
	}

	for attempt := 0; attempt < 5; attempt++ {
		shortCode, err := generateShortCode(6)
		if err != nil {
			return Shortener{}, err
		}

		created, err := s.repo.Create(ctx, cleanURL, shortCode)
		if err == nil {
			return created, nil
		}

		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			continue
		}
		return Shortener{}, err
	}

	return Shortener{}, errors.New("could not generate unique short code")
}

func generateShortCode(length int) (string, error) {
	code := make([]byte, length)
	max := big.NewInt(int64(len(base62Charset)))

	for i := 0; i < length; i++ {
		num, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		code[i] = base62Charset[num.Int64()]
	}
	return string(code), nil
}

func validateURL(raw string) error {
	if raw == "" {
		return ErrInvalidURL
	}
	parsed, err := url.ParseRequestURI(raw)
	if err != nil {
		return ErrInvalidURL
	}
	if (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return ErrInvalidURL
	}
	return nil
}
func (s *URLService) RetrieveURL(ctx context.Context, shortCode string) (Shortener, error) {
	row, err := m.q.GetURLByCode(ctx, shortCode)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Shortener{}, ErrURLNotFound
		}

		return Shortener{}, fmt.Errorf("failed to retrieve URL: %w", err)

	}

	return Shortener{
		ID:          strconv.FormatInt(row.ID, 10),
		URL:         row.Url,
		ShortCode:   row.ShortCode,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
		AccessCount: row.AccessCount,
	}, nil
}
