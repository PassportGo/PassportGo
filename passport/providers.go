package passport

import (
	"strings"

	"github.com/PassportGo/PassportGo/auth"
)

// UseGitHub registra o provider GitHub. OAuth2 padrão.
func (a *App) UseGitHub(cfg auth.ProviderConfig) error {
	return a.oauthProviders.Register(auth.NewGitHubProviderWith(cfg))
}

// UseGoogle registra o provider Google. OAuth2 padrão (OIDC).
func (a *App) UseGoogle(cfg auth.ProviderConfig) error {
	return a.oauthProviders.Register(auth.NewGoogleProviderWith(cfg))
}

// UseDiscord registra o provider Discord. OAuth2 padrão.
func (a *App) UseDiscord(cfg auth.ProviderConfig) error {
	return a.oauthProviders.Register(auth.NewDiscordProviderWith(cfg))
}

// UseTwitch registra o provider Twitch. OAuth2 padrão (API Helix).
func (a *App) UseTwitch(cfg auth.ProviderConfig) error {
	return a.oauthProviders.Register(auth.NewTwitchProviderWith(cfg))
}

// UseBluesky registra o provider Bluesky (AT Protocol).
// clientID é a URL pública do client-metadata.json
// (ex: https://meuapp.com/client-metadata.json).
// callbackURL é a URL de retorno do OAuth.
// isProd é detectado automaticamente pelo prefixo do callbackURL (https://).
func (a *App) UseBluesky(clientID, callbackURL string) error {
	isProd := strings.HasPrefix(callbackURL, "https://")
	b, err := auth.NewBlueskyAuthWith(clientID, callbackURL, isProd)
	if err != nil {
		return err
	}
	a.bluesky = b
	return nil
}

// HasBluesky retorna true se o provider Bluesky foi registrado.
// Necessário para decidir se monta as rotas de Bluesky (begin/callback).
func (a *App) HasBluesky() bool {
	return a.bluesky != nil
}
