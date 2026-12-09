package auth

import (
	"github.com/PassportGo/PassportGo/config"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/PassportGo/PassportGo/models"

	"golang.org/x/oauth2"
)

func NewTwitchProvider() *OAuthProvider {
	return &OAuthProvider{
		Name: "twitch",
		Config: &oauth2.Config{
			ClientID:     os.Getenv("TWITCH_CLIENT_ID"),
			ClientSecret: os.Getenv("TWITCH_CLIENT_SECRET"),
			RedirectURL:  config.BaseURL() + "/auth/twitch/callback",
			Scopes:       []string{"user:read:email"},

			// #nosec G101 -- endpoints OAuth publicos (URLs), nao sao credenciais. ClientID/Secret vem de env vars.
			Endpoint: oauth2.Endpoint{
				AuthURL:  "https://id.twitch.tv/oauth2/authorize",
				TokenURL: "https://id.twitch.tv/oauth2/token",
			},
		},
		Fetch: fetchTwitchUser,
	}
}

type twitchUserData struct {
	ID          string `json:"id"`
	Login       string `json:"login"` // username
	DisplayName string `json:"display_name"`
	Email       string `json:"email"`
}

type twitchResponse struct {
	Data []twitchUserData `json:"data"`
}

func fetchTwitchUser(ctx context.Context, token *oauth2.Token) (*models.User, error) {
	client := oauth2.NewClient(ctx, oauth2.StaticTokenSource(token))
	req, err := http.NewRequest("GET", "https://api.twitch.tv/helix/users", nil)
	if err != nil {
		return nil, err
	}
	// A API Helix exige o Client-Id em todas as requisições
	req.Header.Set("Client-Id", os.Getenv("TWITCH_CLIENT_ID"))

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("twitch users: %d", resp.StatusCode)
	}

	var tr twitchResponse
	if err := json.NewDecoder(resp.Body).Decode(&tr); err != nil {
		return nil, err
	}
	if len(tr.Data) == 0 {
		return nil, fmt.Errorf("twitch: nenhum dado de usuario")
	}
	u := tr.Data[0]

	name := u.DisplayName
	if name == "" {
		name = u.Login
	}

	return &models.User{
		Name:       name,
		Email:      u.Email,
		Provider:   "twitch",
		ProviderID: u.ID,
	}, nil
}

func NewTwitchProviderWith(cfg ProviderConfig) *OAuthProvider {
	clientID := cfg.ClientID
	scopes := cfg.Scopes
	if len(scopes) == 0 {
		scopes = []string{"user:read:email"}
	}
	return &OAuthProvider{
		Name: "twitch",
		Config: &oauth2.Config{
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			RedirectURL:  cfg.RedirectURL,
			Scopes:       scopes,
			Endpoint: oauth2.Endpoint{
				AuthURL:  "https://id.twitch.tv/oauth2/authorize",
				TokenURL: "https://id.twitch.tv/oauth2/token",
			},
		},
		Fetch: func(ctx context.Context, token *oauth2.Token) (*models.User, error) {
			return fetchTwitchUserWithClientID(ctx, token, clientID)
		},
	}
}

func fetchTwitchUserWithClientID(ctx context.Context, token *oauth2.Token, clientID string) (*models.User, error) {
	client := oauth2.NewClient(ctx, oauth2.StaticTokenSource(token))
	req, err := http.NewRequest("GET", "https://api.twitch.tv/helix/users", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Client-Id", clientID)

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("twitch users: %d", resp.StatusCode)
	}

	var tr twitchResponse
	if err := json.NewDecoder(resp.Body).Decode(&tr); err != nil {
		return nil, err
	}
	if len(tr.Data) == 0 {
		return nil, fmt.Errorf("twitch: nenhum dado de usuario")
	}
	u := tr.Data[0]

	name := u.DisplayName
	if name == "" {
		name = u.Login
	}

	return &models.User{
		Name:       name,
		Email:      u.Email,
		Provider:   "twitch",
		ProviderID: u.ID,
	}, nil
}
