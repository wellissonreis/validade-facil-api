package services

import (
	"context"
	"testing"
	"time"

	"validade-facil/backend/internal/core/domain"
)

type authRepositoryStub struct {
	user         domain.User
	passwordHash string
	sessionHash  string
	expiresAt    time.Time
}

func (s *authRepositoryStub) CreateUser(_ context.Context, username, passwordHash string) (domain.User, error) {
	s.user = domain.User{ID: "user-1", Username: username}
	s.passwordHash = passwordHash
	return s.user, nil
}
func (s *authRepositoryStub) FindUserByUsername(context.Context, string) (domain.User, string, error) {
	return s.user, s.passwordHash, nil
}
func (s *authRepositoryStub) CreateSession(_ context.Context, hash, userID string, expiresAt time.Time) error {
	s.sessionHash = hash
	s.expiresAt = expiresAt
	return nil
}
func (s *authRepositoryStub) FindSession(_ context.Context, hash string) (domain.User, time.Time, error) {
	if hash != s.sessionHash {
		return domain.User{}, time.Time{}, domain.ErrNotFound
	}
	return s.user, s.expiresAt, nil
}
func (s *authRepositoryStub) DeleteSession(context.Context, string) error { return nil }

func TestAuthRegisterAndAuthenticate(t *testing.T) {
	repository := &authRepositoryStub{}
	service := NewAuthService(repository, time.Hour)
	result, err := service.Register(context.Background(), " Admin ", "password123")
	if err != nil {
		t.Fatalf("register failed: %v", err)
	}
	if result.User.Username != "admin" || result.Token == "" {
		t.Fatalf("unexpected result: %#v", result)
	}
	user, err := service.Authenticate(context.Background(), result.Token)
	if err != nil || user.ID != "user-1" {
		t.Fatalf("authenticate failed: user=%#v err=%v", user, err)
	}
}

func TestAuthRejectsShortPassword(t *testing.T) {
	service := NewAuthService(&authRepositoryStub{}, time.Hour)
	_, err := service.Register(context.Background(), "admin", "short")
	if err != domain.ErrValidation {
		t.Fatalf("expected validation error, got %v", err)
	}
}
