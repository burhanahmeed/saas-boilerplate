package models

import (
	"time"
)

type Session struct {
	ID        string    `json:"id" db:"id"`
	UserID    string    `json:"userId" db:"user_id"`
	Token     string    `json:"-" db:"token"`
	ExpiresAt time.Time `json:"expiresAt" db:"expires_at"`
	CreatedAt time.Time `json:"createdAt" db:"created_at"`
}

type JWTClaims struct {
	UserID  string   `json:"userId"`
	Email   string   `json:"email"`
	TeamID  string   `json:"teamId,omitempty"`
	IsRefresh bool   `json:"isRefresh,omitempty"`
}
