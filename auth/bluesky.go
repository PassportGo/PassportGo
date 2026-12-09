package auth

import (
	"github.com/PassportGo/PassportGo/config"
	"context"

	"github.com/bluesky-social/indigo/atproto/auth/oauth"
)

type BlueskyAuth struct {
	ClientApp *oauth.ClientApp
}

func NewBlueskyAuth() (*BlueskyAuth, error) {
	base := config.BaseURL()
	clientID := base + "/client-metadata.json"
	callbackURL := base + "/auth/bluesky/callback"
	store := oauth.NewMemStore()

	var app *oauth.ClientApp
	if config.IsProd() {
		// Prod: HTTPS, metadata público
		cfg := oauth.NewPublicConfig(clientID, callbackURL, []string{"atproto"})
		app = oauth.NewClientApp(&cfg, store)
	} else {
		// Dev: loopback (127.0.0.1)
		cfg := oauth.NewLocalhostConfig(callbackURL, []string{"atproto"})
		app = oauth.NewClientApp(&cfg, store)
	}

	return &BlueskyAuth{ClientApp: app}, nil
}

// Inicia o fluxo de autenticação para um handle do Bluesky.
func (b *BlueskyAuth) StartAuthFlow(ctx context.Context, handle string) (string, error) {
	// O SDK resolve o handle, descobre o PDS e retorna a URL de redirecionamento.
	return b.ClientApp.StartAuthFlow(ctx, handle)
}

// Processa o callback e retorna a sessão do usuário.
func (b *BlueskyAuth) ProcessCallback(ctx context.Context, params map[string][]string) (*oauth.ClientSessionData, error) {
	return b.ClientApp.ProcessCallback(ctx, params)
}

// NewBlueskyAuthWith cria o cliente Bluesky com parâmetros explícitos.
// clientID é a URL pública do client-metadata.json
// (ex: https://meuapp.com/client-metadata.json).
// callbackURL é a URL de retorno do OAuth.
// isProd: true → config web (HTTPS), false → config localhost (dev).
func NewBlueskyAuthWith(clientID, callbackURL string, isProd bool) (*BlueskyAuth, error) {
	store := oauth.NewMemStore()

	var app *oauth.ClientApp
	if isProd {
		cfg := oauth.NewPublicConfig(clientID, callbackURL, []string{"atproto"})
		app = oauth.NewClientApp(&cfg, store)
	} else {
		cfg := oauth.NewLocalhostConfig(callbackURL, []string{"atproto"})
		app = oauth.NewClientApp(&cfg, store)
	}
	return &BlueskyAuth{ClientApp: app}, nil
}
