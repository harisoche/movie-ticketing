package repository

import (
	"context"

	"github.com/harisoche/ticketing-api/internal/domain/entity"
)

type UserRepository interface {
	Create(ctx context.Context, user *entity.User) error
	FindByID(ctx context.Context, id int64) (*entity.User, error)
	FindByEmail(ctx context.Context, email string) (*entity.User, error)
	Update(ctx context.Context, user *entity.User) error
	EmailExists(ctx context.Context, email string) (bool, error)
}
