package store

import (
	"context"

	"github.com/Divyamsirswal/url-shortener/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type URLStore struct {
	DB *pgxpool.Pool
}

func (s *URLStore) CreateURL(ctx context.Context, url *models.URL) error {
	query := ` INSERT INTO urls (user_id, original_url, short_code) VALUES ($1, $2, $3) RETURNING id, clicks, created_at`
	return s.DB.QueryRow(ctx, query, url.UserID, url.OriginalURL, url.ShortCode).Scan(&url.ID, &url.Clicks, &url.CreatedAt)
}

func (s *URLStore) GetAndIncrementClicks(ctx context.Context, shortCode string) (string, error) {
	var originalURL string
	query := ` UPDATE urls  SET clicks = clicks + 1  WHERE short_code = $1 RETURNING original_url`
	err := s.DB.QueryRow(ctx, query, shortCode).Scan(&originalURL)
	return originalURL, err
}


