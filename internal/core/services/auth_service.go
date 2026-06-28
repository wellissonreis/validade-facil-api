package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"validade-facil/backend/internal/core/domain"
	"validade-facil/backend/internal/core/ports"
)

type AuthService struct {
	repository ports.AuthRepository
	sessionTTL time.Duration
}

func NewAuthService(repository ports.AuthRepository, sessionTTL time.Duration) *AuthService {
	return &AuthService{repository: repository, sessionTTL: sessionTTL}
}

func (s *AuthService) Register(ctx context.Context, username, password string) (domain.AuthResult, error) {
	username = normalizeUsername(username)
	if username == "" || len(username) > 120 || len(password) < 8 || len(password) > 72 {
		return domain.AuthResult{}, domain.ErrValidation
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return domain.AuthResult{}, err
	}
	user, err := s.repository.CreateUser(ctx, username, string(hash))
	if err != nil {
		return domain.AuthResult{}, err
	}
	return s.createSession(ctx, user)
}

func (s *AuthService) Login(ctx context.Context, username, password string) (domain.AuthResult, error) {
	user, hash, err := s.repository.FindUserByUsername(ctx, normalizeUsername(username))
	if err != nil {
		return domain.AuthResult{}, domain.ErrInvalidCredentials
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return domain.AuthResult{}, domain.ErrInvalidCredentials
	}
	return s.createSession(ctx, user)
}

func (s *AuthService) Authenticate(ctx context.Context, token string) (domain.User, error) {
	if token == "" {
		return domain.User{}, domain.ErrUnauthorized
	}
	user, expiresAt, err := s.repository.FindSession(ctx, tokenHash(token))
	if err != nil || time.Now().After(expiresAt) {
		return domain.User{}, domain.ErrUnauthorized
	}
	return user, nil
}

func (s *AuthService) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	return s.repository.DeleteSession(ctx, tokenHash(token))
}

func (s *AuthService) createSession(ctx context.Context, user domain.User) (domain.AuthResult, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return domain.AuthResult{}, err
	}
	token := hex.EncodeToString(bytes)
	expiresAt := time.Now().Add(s.sessionTTL)
	if err := s.repository.CreateSession(ctx, tokenHash(token), user.ID, expiresAt); err != nil {
		return domain.AuthResult{}, err
	}
	return domain.AuthResult{Token: token, ExpiresAt: expiresAt, User: user}, nil
}

func tokenHash(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

func normalizeUsername(username string) string { return strings.ToLower(strings.TrimSpace(username)) }
