package repository

import (
	"context"

	"github.com/google/uuid"

	"github.com/harisoche/ticketing-api/internal/domain/entity"
)

type AuthSessionRepository interface {
	Create(ctx context.Context, session *entity.AuthSession) error
	FindActiveByID(ctx context.Context, id uuid.UUID) (*entity.AuthSession, error)
	Revoke(ctx context.Context, id uuid.UUID) error
}
