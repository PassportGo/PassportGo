package passport

import (
	"errors"
	"fmt"

	"github.com/PassportGo/PassportGo/auth"
)

// New cria a App. Nenhum banco é criado silenciosamente — Store é obrigatório.
// Nenhum provider é registrado — use UseGitHub/UseGoogle/... para adicionar.
// Nenhuma rota é montada — o consumidor chama app.Login(), app.OAuthBegin(), etc.
func New(cfg Config) (*App, error) {
	if cfg.Store == nil {
		return nil, errors.New("passport: Config.Store é obrigatório")
	}
	cfg.applyDefaults()

	sessions := auth.NewSessionStore()
	registry := auth.NewRegistry()
	if err := registry.Use(auth.LocalStrategy{Store: cfg.Store}); err != nil {
		return nil, fmt.Errorf("passport: local strategy: %w", err)
	}

	app := &App{
		cfg:            cfg,
		store:          cfg.Store,
		sessions:       sessions,
		registry:       registry,
		oauthProviders: auth.NewOAuthRegistry(),
		stopCh:         make(chan struct{}),
	}
	go app.sessionCleaner(cfg.SessionTTL)
	return app, nil
}
