package store

import (
	"context"

	"github.com/PassportGo/PassportGo/models"
)

type UserStore interface {
	Save(ctx context.Context, u models.User) error
	FindByEmail(ctx context.Context, email string) (models.User, error)
	Ping(ctx context.Context) error
	Close() error
}
