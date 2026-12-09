// auth/passport.go
package auth

import (
	"context"
	"errors"
	"net/http"

	"github.com/PassportGo/PassportGo/models"
)

type Strategy interface {
	Name() string
	Authenticate(r *http.Request) (*models.User, error)
}

var (
	ErrInvalidCredentials = errors.New("credenciais invalidas")
	ErrInvalidBody        = errors.New("corpo da requisicao invalido")
)

type ctxKey struct {
	name string
}

var userKey = ctxKey{"auth.user"}

func WithUser(ctx context.Context, u *models.User) context.Context {
	return context.WithValue(ctx, userKey, u)
}

func UserFromContext(ctx context.Context) (*models.User, bool) {
	u, ok := ctx.Value(userKey).(*models.User)
	return u, ok
}
