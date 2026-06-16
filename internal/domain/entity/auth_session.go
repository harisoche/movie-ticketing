package entity

import (
	"time"

	"github.com/google/uuid"
)

type AuthSession struct {
	ID        uuid.UUID
	UserID    int64
	ExpiresAt time.Time
	RevokedAt *time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
}
