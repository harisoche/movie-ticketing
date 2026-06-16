package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/harisoche/ticketing-api/internal/domain"
	"github.com/harisoche/ticketing-api/internal/domain/entity"
	"github.com/harisoche/ticketing-api/internal/infrastructure/jwt"
)

type stubUserRepo struct {
	byEmail map[string]*entity.User
	byID    map[int64]*entity.User
	nextID  int64
}

func newStubUserRepo() *stubUserRepo {
	return &stubUserRepo{
		byEmail: map[string]*entity.User{},
		byID:    map[int64]*entity.User{},
		nextID:  1,
	}
}

func (s *stubUserRepo) Create(_ context.Context, u *entity.User) error {
	if _, ok := s.byEmail[u.Email]; ok {
		return errors.New("duplicate")
	}
	u.ID = s.nextID
	s.nextID++
	u.CreatedAt = time.Now()
	u.UpdatedAt = u.CreatedAt
	s.byEmail[u.Email] = u
	s.byID[u.ID] = u
	return nil
}

func (s *stubUserRepo) FindByID(_ context.Context, id int64) (*entity.User, error) {
	u, ok := s.byID[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return u, nil
}

func (s *stubUserRepo) FindByEmail(_ context.Context, email string) (*entity.User, error) {
	u, ok := s.byEmail[email]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return u, nil
}

func (s *stubUserRepo) Update(_ context.Context, u *entity.User) error {
	if _, ok := s.byID[u.ID]; !ok {
		return domain.ErrNotFound
	}
	u.UpdatedAt = time.Now()
	s.byID[u.ID] = u
	s.byEmail[u.Email] = u
	return nil
}

func (s *stubUserRepo) EmailExists(_ context.Context, email string) (bool, error) {
	_, ok := s.byEmail[email]
	return ok, nil
}

type stubSessionRepo struct {
	sessions map[uuid.UUID]*entity.AuthSession
}

func newStubSessionRepo() *stubSessionRepo {
	return &stubSessionRepo{sessions: map[uuid.UUID]*entity.AuthSession{}}
}

func (s *stubSessionRepo) Create(_ context.Context, sess *entity.AuthSession) error {
	now := time.Now()
	sess.CreatedAt = now
	sess.UpdatedAt = now
	s.sessions[sess.ID] = sess
	return nil
}

func (s *stubSessionRepo) FindActiveByID(_ context.Context, id uuid.UUID) (*entity.AuthSession, error) {
	sess, ok := s.sessions[id]
	if !ok || sess.RevokedAt != nil || sess.ExpiresAt.Before(time.Now()) {
		return nil, domain.ErrNotFound
	}
	return sess, nil
}

func (s *stubSessionRepo) Revoke(_ context.Context, id uuid.UUID) error {
	sess, ok := s.sessions[id]
	if !ok {
		return domain.ErrNotFound
	}
	now := time.Now()
	sess.RevokedAt = &now
	return nil
}

type plainHasher struct{}

func (plainHasher) Hash(p string) (string, error) { return "hashed:" + p, nil }
func (plainHasher) Verify(hash, plain string) error {
	if hash == "hashed:"+plain {
		return nil
	}
	return errors.New("mismatch")
}

func newAuthUC() (AuthUseCase, *stubUserRepo, *stubSessionRepo) {
	users := newStubUserRepo()
	sessions := newStubSessionRepo()
	jwtSvc := jwt.NewService("test-secret", "ticketing-api")
	uc := NewAuthUseCase(users, sessions, plainHasher{}, jwtSvc, time.Hour)
	return uc, users, sessions
}

func TestRegister_Success(t *testing.T) {
	uc, users, _ := newAuthUC()
	res, err := uc.Register(context.Background(), "  Haris  ", "  HARIS@EXAMPLE.COM ", "password123")
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if res.User.Email != "haris@example.com" {
		t.Fatalf("expected lowercased trimmed email, got %q", res.User.Email)
	}
	if res.User.Name != "Haris" {
		t.Fatalf("expected trimmed name 'Haris', got %q", res.User.Name)
	}
	if res.AccessToken == "" {
		t.Fatalf("expected access token")
	}
	if _, ok := users.byEmail["haris@example.com"]; !ok {
		t.Fatalf("user not stored")
	}
}

func TestRegister_DuplicateEmail(t *testing.T) {
	uc, _, _ := newAuthUC()
	if _, err := uc.Register(context.Background(), "A", "dup@example.com", "password123"); err != nil {
		t.Fatalf("first register: %v", err)
	}
	_, err := uc.Register(context.Background(), "B", "DUP@example.com", "password123")
	if !errors.Is(err, domain.ErrEmailTaken) {
		t.Fatalf("expected ErrEmailTaken, got %v", err)
	}
}

func TestLogin_Success(t *testing.T) {
	uc, _, sessions := newAuthUC()
	if _, err := uc.Register(context.Background(), "A", "login@example.com", "secretpass"); err != nil {
		t.Fatalf("register: %v", err)
	}
	res, err := uc.Login(context.Background(), "LOGIN@example.com", "secretpass")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if res.AccessToken == "" {
		t.Fatalf("expected token")
	}
	if len(sessions.sessions) != 2 {
		t.Fatalf("expected 2 sessions (register + login), got %d", len(sessions.sessions))
	}
}

func TestLogin_WrongPassword(t *testing.T) {
	uc, _, _ := newAuthUC()
	_, _ = uc.Register(context.Background(), "A", "wp@example.com", "rightpass")
	_, err := uc.Login(context.Background(), "wp@example.com", "wrongpass")
	if !errors.Is(err, domain.ErrInvalidCredential) {
		t.Fatalf("expected ErrInvalidCredential, got %v", err)
	}
}

func TestLogin_UnknownEmail(t *testing.T) {
	uc, _, _ := newAuthUC()
	_, err := uc.Login(context.Background(), "nobody@example.com", "x")
	if !errors.Is(err, domain.ErrInvalidCredential) {
		t.Fatalf("expected ErrInvalidCredential, got %v", err)
	}
}

func TestLogout_RevokesSession(t *testing.T) {
	uc, _, sessions := newAuthUC()
	if _, err := uc.Register(context.Background(), "A", "lo@example.com", "secretpass"); err != nil {
		t.Fatalf("register: %v", err)
	}
	var sid uuid.UUID
	for k := range sessions.sessions {
		sid = k
	}
	if err := uc.Logout(context.Background(), sid); err != nil {
		t.Fatalf("logout: %v", err)
	}
	if sessions.sessions[sid].RevokedAt == nil {
		t.Fatalf("expected session revoked")
	}
}
