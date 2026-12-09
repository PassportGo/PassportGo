package passport

import (
	"github.com/PassportGo/PassportGo/models"
	"context"
)

// User é o tipo público — alias direto do models.User (mesmos campos).
type User = models.User

// UserStore é o contrato de persistência. SQLite/Postgres/Memory implementam.
type UserStore interface {
	Save(ctx context.Context, u User) error
	FindByEmail(ctx context.Context, email string) (User, error)
	Ping(ctx context.Context) error
	Close() error
}
