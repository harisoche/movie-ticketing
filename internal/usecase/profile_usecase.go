package usecase

import (
	"context"
	"strings"

	"github.com/harisoche/ticketing-api/internal/domain/entity"
	"github.com/harisoche/ticketing-api/internal/domain/repository"
)

type ProfileUseCase interface {
	Get(ctx context.Context, userID int64) (*entity.User, error)
	UpdateName(ctx context.Context, userID int64, name string) (*entity.User, error)
}

type profileUseCase struct {
	users repository.UserRepository
}

func NewProfileUseCase(users repository.UserRepository) ProfileUseCase {
	return &profileUseCase{users: users}
}

func (u *profileUseCase) Get(ctx context.Context, userID int64) (*entity.User, error) {
	return u.users.FindByID(ctx, userID)
}

func (u *profileUseCase) UpdateName(ctx context.Context, userID int64, name string) (*entity.User, error) {
	user, err := u.users.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	user.Name = strings.TrimSpace(name)
	if err := u.users.Update(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}
