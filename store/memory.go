package store

import (
	"context"
	"errors"
	"strings"
	"sync"

	"github.com/PassportGo/PassportGo/models"
)

var (
	ErrUserNotFound = errors.New("usuario nao encontrado")
	ErrEmailExists  = errors.New("email ja cadastrado")
)

type MemoryStore struct {
	mu    sync.RWMutex
	users map[string]models.User // chave: email normalizado
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{users: make(map[string]models.User)}
}

// normalizeEmail evita "Joao@X.com" e "joao@x.com" virarem contas diferentes.
func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func (s *MemoryStore) Save(ctx context.Context, u models.User) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	key := normalizeEmail(u.Email)
	if key == "" {
		return errors.New("email vazio")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.users[key]; exists {
		return ErrEmailExists
	}

	u.Email = key // guarda normalizado
	s.users[key] = u
	return nil
}

func (s *MemoryStore) FindByEmail(ctx context.Context, email string) (models.User, error) {
	if err := ctx.Err(); err != nil {
		return models.User{}, err
	}

	key := normalizeEmail(email)

	s.mu.RLock()
	defer s.mu.RUnlock()

	u, ok := s.users[key]
	if !ok {
		return models.User{}, ErrUserNotFound
	}
	return u, nil
}
