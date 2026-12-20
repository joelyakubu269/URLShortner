package main

import (
	"context"
	"crypto/rand"
	"errors"
	"math/big"
	"strings"
)

var ErrInvalidURL = errors.New("invalid URL: must be a valid http or https URL")

const base62Charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

type URLService struct {
	repo URLRepository
}

func (s *URLService) Create(ctx context.Context, rawURL string) (Shortener, error) {
	cleanURL := strings.TrimSpace(rawURL)         // cleaned the url and removed whitespaces
	if err := validateURL(cleanURL); err != nil { // now i check if the url is valid
		return Shortener{}, err
	}
	// this block is for rare cases where short codes collide or exsist already
	// so we make 5 attempts equivalent to the number of slim chances we got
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
