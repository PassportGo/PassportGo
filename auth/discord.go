package auth

import (
	"github.com/PassportGo/PassportGo/config"
	"github.com/PassportGo/PassportGo/models"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"golang.org/x/oauth2"
)

// internal/auth/discord.go
func NewDiscordProvider() *OAuthProvider {
	return &OAuthProvider{
		Name: "discord",
		Config: &oauth2.Config{
			ClientID:     os.Getenv("DISCORD_CLIENT_ID"),
			ClientSecret: os.Getenv("DISCORD_CLIENT_SECRET"),
			RedirectURL:  config.BaseURL() + "/auth/discord/callback",
			Scopes:       []string{"identify", "email"},
			//#nosec G101 -- endpoints OAuth publicos (URLs), nao sao credenciais. ClientID/Secret vem de env vars.
			Endpoint: oauth2.Endpoint{
				AuthURL:  "https://discord.com/oauth2/authorize",
				TokenURL: "https://discord.com/api/oauth2/token",
			},
		},
		Fetch: fetchDiscordUser,
	}
}

type discordUser struct {
	ID         string `json:"id"`
	Email      string `json:"email"`
	Username   string `json:"username"`
	GlobalName string `json:"global_name"`
}

func fetchDiscordUser(ctx context.Context, token *oauth2.Token) (*models.User, error) {
	client := oauth2.NewClient(ctx, oauth2.StaticTokenSource(token))
	resp, err := client.Get("https://discord.com/api/users/@me")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("discord userinfo: %d", resp.StatusCode)
	}
	var d discordUser
	if err := json.NewDecoder(resp.Body).Decode(&d); err != nil {
		return nil, err
	}

	name := d.GlobalName
	if name == "" {
		name = d.Username
	}

	return &models.User{
		Name:       d.GlobalName,
		Email:      d.Email,
		Provider:   "discord",
		ProviderID: d.ID,
	}, nil
}

func NewDiscordProviderWith(cfg ProviderConfig) *OAuthProvider {
	scopes := cfg.Scopes
	if len(scopes) == 0 {
		scopes = []string{"identify", "email"}
	}
	return &OAuthProvider{
		Name: "discord",
		Config: &oauth2.Config{
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			RedirectURL:  cfg.RedirectURL,
			Scopes:       scopes,
			Endpoint: oauth2.Endpoint{
				AuthURL:  "https://discord.com/oauth2/authorize",
				TokenURL: "https://discord.com/api/oauth2/token",
			},
		},
		Fetch: fetchDiscordUser,
	}
}
