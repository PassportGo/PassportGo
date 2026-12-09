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
	"golang.org/x/oauth2/google"
)

func NewGoogleProvider() *OAuthProvider {
	return &OAuthProvider{
		Name: "google",
		Config: &oauth2.Config{
			ClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
			ClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
			RedirectURL:  config.BaseURL() + "/auth/google/callback",
			Scopes:       []string{"openid", "email", "profile"},
			Endpoint:     google.Endpoint,
		},
		Fetch: fetchGoogleUser,
	}
}

type googleUser struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}

func fetchGoogleUser(ctx context.Context, token *oauth2.Token) (*models.User, error) {
	client := oauth2.NewClient(ctx, oauth2.StaticTokenSource(token))
	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("google userinfo: %d", resp.StatusCode)
	}
	var g googleUser
	if err := json.NewDecoder(resp.Body).Decode(&g); err != nil {
		return nil, err
	}
	return &models.User{
		Name:       g.Name,
		Email:      g.Email,
		Provider:   "google",
		ProviderID: g.ID,
	}, nil
}

func NewGoogleProviderWith(cfg ProviderConfig) *OAuthProvider {
	scopes := cfg.Scopes
	if len(scopes) == 0 {
		scopes = []string{"openid", "email", "profile"}
	}
	return &OAuthProvider{
		Name: "google",
		Config: &oauth2.Config{
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			RedirectURL:  cfg.RedirectURL,
			Scopes:       scopes,
			Endpoint:     google.Endpoint,
		},
		Fetch: fetchGoogleUser,
	}
}
