package models

import "time"

type URL struct {
	ID          int       `json:"id"`
	UserID      int       `json:"user_id"`
	OriginalURL string    `json:"original_url" binding:"required,url"`
	ShortCode   string    `json:"short_code"`
	Clicks      int       `json:"clicks"`
	CreatedAt   time.Time `json:"created_at"`
}
