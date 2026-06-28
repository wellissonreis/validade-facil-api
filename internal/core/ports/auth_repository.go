package ports

import (
	"context"
	"time"

	"validade-facil/backend/internal/core/domain"
)

type AuthRepository interface {
	CreateUser(context.Context, string, string) (domain.User, error)
	FindUserByUsername(context.Context, string) (domain.User, string, error)
	CreateSession(context.Context, string, string, time.Time) error
	FindSession(context.Context, string) (domain.User, time.Time, error)
	DeleteSession(context.Context, string) error
}
