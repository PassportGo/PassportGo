package auth

import (
	"context"
	"errors"
	"sync"

	"github.com/PassportGo/PassportGo/models"

	"golang.org/x/oauth2"
)

var ErrProviderNotFound = errors.New("provider nao registrado")

// OAuthProvider junta tudo que um provider OAuth precisa:
// nome, config e como buscar o usuário.
type OAuthProvider struct {
	Name   string
	Config *oauth2.Config
	Fetch  func(ctx context.Context, token *oauth2.Token) (*models.User, error)
}

type OAuthRegistry struct {
	mu        sync.RWMutex
	providers map[string]*OAuthProvider
}

func NewOAuthRegistry() *OAuthRegistry {
	return &OAuthRegistry{providers: make(map[string]*OAuthProvider)}
}

func (r *OAuthRegistry) Register(p *OAuthProvider) error {
	if p == nil {
		return errors.New("provider nil")
	}
	if p.Name == "" {
		return errors.New("provider sem nome")
	}
	if p.Config == nil {
		return errors.New("provider sem config")
	}
	if p.Fetch == nil {
		return errors.New("provider sem fetch")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.providers[p.Name]; exists {
		return errors.New("provider ja registrado: " + p.Name)
	}
	r.providers[p.Name] = p
	return nil
}

func (r *OAuthRegistry) Get(name string) (*OAuthProvider, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.providers[name]
	return p, ok
}
