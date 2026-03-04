package models

import "time"

type User struct {
	ID           int       `json:"id"`
	Email        string    `json:"email" binding:"required,email"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

type AutoPayload struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}
