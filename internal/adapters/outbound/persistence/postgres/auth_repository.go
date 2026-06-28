package postgres

import (
	"context"
	"database/sql"
	"time"

	"validade-facil/backend/internal/core/domain"
)

type AuthRepository struct{ db *sql.DB }

func NewAuthRepository(db *sql.DB) *AuthRepository { return &AuthRepository{db: db} }

func (r *AuthRepository) CreateUser(ctx context.Context, username, passwordHash string) (domain.User, error) {
	var user domain.User
	err := r.db.QueryRowContext(ctx, `INSERT INTO validade.users (username,password_hash) VALUES ($1,$2) RETURNING id,username,created_at`, username, passwordHash).Scan(&user.ID, &user.Username, &user.CreatedAt)
	return user, translateError(err)
}

func (r *AuthRepository) FindUserByUsername(ctx context.Context, username string) (domain.User, string, error) {
	var user domain.User
	var hash string
	err := r.db.QueryRowContext(ctx, `SELECT id,username,created_at,password_hash FROM validade.users WHERE username=$1 AND active`, username).Scan(&user.ID, &user.Username, &user.CreatedAt, &hash)
	return user, hash, translateNotFound(err)
}

func (r *AuthRepository) CreateSession(ctx context.Context, tokenHash, userID string, expiresAt time.Time) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO validade.sessions (token_hash,user_id,expires_at) VALUES ($1,$2,$3)`, tokenHash, userID, expiresAt)
	return err
}

func (r *AuthRepository) FindSession(ctx context.Context, tokenHash string) (domain.User, time.Time, error) {
	var user domain.User
	var expiresAt time.Time
	err := r.db.QueryRowContext(ctx, `SELECT u.id,u.username,u.created_at,s.expires_at FROM validade.sessions s JOIN validade.users u ON u.id=s.user_id WHERE s.token_hash=$1 AND s.expires_at>now() AND u.active`, tokenHash).Scan(&user.ID, &user.Username, &user.CreatedAt, &expiresAt)
	return user, expiresAt, translateNotFound(err)
}

func (r *AuthRepository) DeleteSession(ctx context.Context, tokenHash string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM validade.sessions WHERE token_hash=$1`, tokenHash)
	return err
}
