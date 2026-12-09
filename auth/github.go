package auth

import (
	"github.com/PassportGo/PassportGo/config"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"

	"github.com/PassportGo/PassportGo/models"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/github"
)

func NewGitHubProvider() *OAuthProvider {
	return &OAuthProvider{
		Name: "github",
		Config: &oauth2.Config{
			ClientID:     os.Getenv("GITHUB_CLIENT_ID"),
			ClientSecret: os.Getenv("GITHUB_CLIENT_SECRET"),
			RedirectURL:  config.BaseURL() + "/auth/github/callback",
			Scopes:       []string{"read:user", "user:email"},
			Endpoint:     github.Endpoint,
		},
		Fetch: fetchGitHubUser,
	}
}

type githubUser struct {
	ID    int64  `json:"id"`
	Login string `json:"login"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type githubEmail struct {
	Email    string `json:"email"`
	Primary  bool   `json:"primary"`
	Verified bool   `json:"verified"`
}

func fetchGitHubUser(ctx context.Context, token *oauth2.Token) (*models.User, error) {
	client := oauth2.NewClient(ctx, oauth2.StaticTokenSource(token))

	resp, err := client.Get("https://api.github.com/user")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github user: %d", resp.StatusCode)
	}
	var gu githubUser
	if err := json.NewDecoder(resp.Body).Decode(&gu); err != nil {
		return nil, err
	}

	email := gu.Email
	if email == "" {
		resp, err := client.Get("https://api.github.com/user/emails")
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("github emails: %d", resp.StatusCode)
		}
		var emails []githubEmail
		if err := json.NewDecoder(resp.Body).Decode(&emails); err != nil {
			return nil, err
		}
		for _, e := range emails {
			if e.Primary && e.Verified {
				email = e.Email
				break
			}
		}
		if email == "" {
			return nil, errors.New("sem email verificado no github")
		}
	}

	name := gu.Name
	if name == "" {
		name = gu.Login
	}

	return &models.User{
		Name:       name,
		Email:      email,
		Provider:   "github",
		ProviderID: fmt.Sprintf("%d", gu.ID),
	}, nil
}

// NewGitHubProviderWith cria o provider com credenciais explícitas.
// Diferente de NewGitHubProvider, NÃO lê env vars — o consumidor decide
// tudo: ClientID, ClientSecret, RedirectURL e Scopes.
func NewGitHubProviderWith(cfg ProviderConfig) *OAuthProvider {
	scopes := cfg.Scopes
	if len(scopes) == 0 {
		scopes = []string{"read:user", "user:email"}
	}
	return &OAuthProvider{
		Name: "github",
		Config: &oauth2.Config{
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			RedirectURL:  cfg.RedirectURL,
			Scopes:       scopes,
			Endpoint:     github.Endpoint,
		},
		Fetch: fetchGitHubUser,
	}
}
