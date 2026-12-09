package auth

import (
	"errors"
	"fmt"
	"net/http"
	"sync"
)

type Registry struct {
	mu         sync.RWMutex
	strategies map[string]Strategy
}

func NewRegistry() *Registry {
	return &Registry{strategies: make(map[string]Strategy)}
}

func (rg *Registry) Use(s Strategy) error {
	if s == nil {
		return fmt.Errorf("auth: strategy nil")
	}
	rg.mu.Lock()
	defer rg.mu.Unlock()
	name := s.Name()
	if _, exists := rg.strategies[name]; exists {
		return fmt.Errorf("auth: strategy %q ja registrada", name)
	}
	rg.strategies[name] = s
	return nil
}

func (rg *Registry) Get(name string) (Strategy, bool) {
	rg.mu.RLock()
	defer rg.mu.RUnlock()
	s, ok := rg.strategies[name]
	return s, ok
}

func (rg *Registry) Middleware(name string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			s, ok := rg.Get(name)
			if !ok {
				http.Error(w, "strategy indisponivel", http.StatusInternalServerError)
				return
			}


			user, err := s.Authenticate(r)
			if err != nil {
				if errors.Is(err, ErrInvalidBody) {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
				// tudo mais vira 401 genérico — NÃO vaza qual erro específico
				http.Error(w, "credenciais invalidas", http.StatusUnauthorized)
				return
			}

			// grava no context e chama o próximo com a nova request
			ctx := WithUser(r.Context(), user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
