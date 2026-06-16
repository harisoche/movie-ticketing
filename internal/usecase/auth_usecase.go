package usecase

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/harisoche/ticketing-api/internal/domain"
	"github.com/harisoche/ticketing-api/internal/domain/entity"
	"github.com/harisoche/ticketing-api/internal/domain/repository"
	"github.com/harisoche/ticketing-api/internal/infrastructure/jwt"
	"github.com/harisoche/ticketing-api/internal/infrastructure/password"
)

type AuthResult struct {
	AccessToken string
	TokenType   string
	ExpiresIn   int64
	User        *entity.User
}

type AuthUseCase interface {
	Register(ctx context.Context, name, email, plainPassword string) (*AuthResult, error)
	Login(ctx context.Context, email, plainPassword string) (*AuthResult, error)
	Logout(ctx context.Context, sessionID uuid.UUID) error
}

type authUseCase struct {
	users    repository.UserRepository
	sessions repository.AuthSessionRepository
	hasher   password.Hasher
	jwt      jwt.Service
	ttl      time.Duration
}

func NewAuthUseCase(
	users repository.UserRepository,
	sessions repository.AuthSessionRepository,
	hasher password.Hasher,
	jwtSvc jwt.Service,
	ttl time.Duration,
) AuthUseCase {
	return &authUseCase{
		users:    users,
		sessions: sessions,
		hasher:   hasher,
		jwt:      jwtSvc,
		ttl:      ttl,
	}
}

func (u *authUseCase) Register(ctx context.Context, name, email, plainPassword string) (*AuthResult, error) {
	email = normalizeEmail(email)
	name = strings.TrimSpace(name)

	exists, err := u.users.EmailExists(ctx, email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, domain.ErrEmailTaken
	}

	hash, err := u.hasher.Hash(plainPassword)
	if err != nil {
		return nil, err
	}

	user := &entity.User{
		Name:         name,
		Email:        email,
		PasswordHash: hash,
	}
	if err := u.users.Create(ctx, user); err != nil {
		return nil, err
	}

	return u.issueToken(ctx, user)
}

func (u *authUseCase) Login(ctx context.Context, email, plainPassword string) (*AuthResult, error) {
	email = normalizeEmail(email)

	user, err := u.users.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, domain.ErrInvalidCredential
		}
		return nil, err
	}

	if err := u.hasher.Verify(user.PasswordHash, plainPassword); err != nil {
		return nil, domain.ErrInvalidCredential
	}

	return u.issueToken(ctx, user)
}

func (u *authUseCase) Logout(ctx context.Context, sessionID uuid.UUID) error {
	if err := u.sessions.Revoke(ctx, sessionID); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil
		}
		return err
	}
	return nil
}

func (u *authUseCase) issueToken(ctx context.Context, user *entity.User) (*AuthResult, error) {
	sessionID := uuid.New()
	expiresAt := time.Now().UTC().Add(u.ttl)

	if err := u.sessions.Create(ctx, &entity.AuthSession{
		ID:        sessionID,
		UserID:    user.ID,
		ExpiresAt: expiresAt,
	}); err != nil {
		return nil, err
	}

	token, _, err := u.jwt.Generate(user.ID, sessionID, u.ttl)
	if err != nil {
		return nil, err
	}

	return &AuthResult{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresIn:   int64(u.ttl.Seconds()),
		User:        user,
	}, nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
