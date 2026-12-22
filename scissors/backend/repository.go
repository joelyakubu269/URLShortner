package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"time"

	db "scissors/backend/db/sqlc"
)

// Open/Closed Contract: Service & Handlers depend ONLY on this interface
type URLRepository interface {
	Create(ctx context.Context, originalURL, shortCode string) (Shortener, error)
	Retrieve(ctx context.Context, shortCode string) (Shortener, error)
	UpdateURL(ctx context.Context, shortCode string, originalURL string) (Shortener, error)
	Delete(ctx context.Context, shortCode string) error
}

type MySQLAdapter struct {
	q db.Querier
}

func NewMySQLAdapter(sqlDB *sql.DB) *MySQLAdapter {
	return &MySQLAdapter{q: db.New(sqlDB)}
}

func (m *MySQLAdapter) Create(ctx context.Context, originalURL, shortCode string) (Shortener, error) {
	now := time.Now().UTC().Truncate(time.Second)

	res, err := m.q.CreateURL(ctx, db.CreateURLParams{
		Url:       originalURL,
		ShortCode: shortCode,
		CreatedAt: now,
		UpdatedAt: now,
	})
	if err != nil {
		return Shortener{}, err
	}

	idInt64, err := res.LastInsertId()
	if err != nil {
		return Shortener{}, err
	}

	row, err := m.q.GetURLByID(ctx, idInt64)
	if err != nil {
		return Shortener{}, err
	}

	return Shortener{
		ID:        strconv.FormatInt(row.ID, 10),
		URL:       row.Url,
		ShortCode: row.ShortCode,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}, nil
}
func (m *MySQLAdapter) Retrieve(
	ctx context.Context,
	shortCode string,
) (Shortener, error) {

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
		AccessCount: int(row.AccessCount),
	}, nil
}
func (m *MySQLAdapter) UpdateURL(ctx context.Context, shortCode, originalURL string) (Shortener, error) {
	now := time.Now().UTC().Truncate(time.Second)

	_, err := m.q.UpdateURL(ctx, db.UpdateURLParams{
		Url:       originalURL,
		UpdatedAt: now,
		ShortCode: shortCode,
	})
	if err != nil {
		return Shortener{}, err
	}

	row, err := m.q.GetURLByCode(ctx, shortCode)
	if errors.Is(err, sql.ErrNoRows) {
		return Shortener{}, ErrURLNotFound
	}
	if err != nil {
		return Shortener{}, err
	}

	return Shortener{
		ID:          strconv.FormatInt(row.ID, 10),
		URL:         row.Url,
		ShortCode:   row.ShortCode,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
		AccessCount: int(row.AccessCount),
	}, nil
}
func (m *MySQLAdapter) Delete(ctx context.Context, shortCode string) error {
	rows, err := m.q.DeleteURL(ctx, shortCode)
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrURLNotFound
	}
	return nil
}
