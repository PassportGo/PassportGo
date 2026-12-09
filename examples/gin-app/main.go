package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/PassportGo/PassportGo/auth"
	"github.com/PassportGo/PassportGo/passport"
	pgin "github.com/PassportGo/PassportGo/passport/gin"
	"github.com/PassportGo/PassportGo/store"
)

func main() {
	loadDotEnv(".env")

	port := getEnv("PORT", "8080")
	baseURL := "http://localhost:" + port

	app := mustBuildApp()
	defer func() { _ = app.Shutdown() }()

	registerProviders(app, baseURL, port)

	r := buildRouter(app, baseURL, port)

	log.Printf("demo em :%s (baseURL=%s)", port, baseURL)
	log.Fatal(r.Run(":" + port))
}

// ── Setup ──────────────────────────────────────────────────────

func mustBuildApp() *passport.App {
	st, err := store.NewSQLiteStore("./demo.db")
	if err != nil {
		log.Fatalf("store: %v", err)
	}
	app, err := passport.New(passport.Config{Store: st})
	if err != nil {
		log.Fatalf("passport: %v", err)
	}
	return app
}

// registerProviders lê as env vars e registra só os providers configurados.
// Um provider é "configurado" quando sua env var de ClientID não está vazia.
func registerProviders(app *passport.App, baseURL, port string) {
	providers := []struct {
		name      string
		idEnv     string
		secretEnv string
		setup     func(*passport.App, auth.ProviderConfig) error
	}{
		{"github", "GITHUB_CLIENT_ID", "GITHUB_CLIENT_SECRET", func(a *passport.App, c auth.ProviderConfig) error { return a.UseGitHub(c) }},
		{"google", "GOOGLE_CLIENT_ID", "GOOGLE_CLIENT_SECRET", func(a *passport.App, c auth.ProviderConfig) error { return a.UseGoogle(c) }},
		{"discord", "DISCORD_CLIENT_ID", "DISCORD_CLIENT_SECRET", func(a *passport.App, c auth.ProviderConfig) error { return a.UseDiscord(c) }},
		{"twitch", "TWITCH_CLIENT_ID", "TWITCH_CLIENT_SECRET", func(a *passport.App, c auth.ProviderConfig) error { return a.UseTwitch(c) }},
	}

	for _, p := range providers {
		id := os.Getenv(p.idEnv)
		if id == "" {
			continue
		}
		if err := p.setup(app, auth.ProviderConfig{
			ClientID:     id,
			ClientSecret: os.Getenv(p.secretEnv),
			RedirectURL:  baseURL + "/oauth/" + p.name + "/callback",
		}); err != nil {
			log.Fatalf("%s: %v", p.name, err)
		}
		log.Printf("%s habilitado", p.name)
	}

	if os.Getenv("BLUESKY_ENABLED") == "true" {
		// Loopback: client_id = "http://localhost", redirect_uri = 127.0.0.1
		if err := app.UseBluesky(
			"http://localhost",
			"http://127.0.0.1:"+port+"/oauth/bluesky/callback",
		); err != nil {
			log.Fatalf("bluesky: %v", err)
		}
		log.Println("Bluesky habilitado (loopback)")
	}
}

// buildRouter monta o Gin com as rotas que o consumidor escolheu.
// Nada é mágico: cada path é decisão explícita daqui.
func buildRouter(app *passport.App, baseURL, port string) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	_ = r.SetTrustedProxies(nil)

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Auth local
	r.POST("/api/register", pgin.Register(app))
	r.POST("/api/login", pgin.Login(app))
	r.POST("/api/logout", pgin.Logout(app))

	// OAuth genérico (GitHub, Google, Discord, Twitch)
	r.GET("/oauth/:provider", pgin.OAuthBegin(app))
	r.GET("/oauth/:provider/callback", pgin.OAuthCallback(app, "/api/me"))

	// Bluesky (rotas próprias, sem :provider)
	if app.HasBluesky() {
		r.GET("/oauth/bluesky", pgin.BlueskyBegin(app))
		r.GET("/oauth/bluesky/callback", pgin.BlueskyCallback(app, "/api/me"))
		r.GET("/client-metadata.json", pgin.ClientMetadata(app, baseURL))
	}

	// Rota protegida
	r.GET("/api/me", pgin.RequireAuth(app), func(c *gin.Context) {
		user, err := pgin.CurrentUser(c, app)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "nao autenticado"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"name": user.Name, "email": user.Email})
	})

	// Log das rotas registradas (útil em dev)
	for _, ri := range r.Routes() {
		log.Printf("%-6s %s", ri.Method, ri.Path)
	}

	return r
}

// ── Helpers ────────────────────────────────────────────────────

// getEnv devolve a env var, ou o fallback se estiver vazia.
func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// loadDotEnv carrega .env se existir. Formato simples: KEY=VALUE por linha,
// # para comentário, sem suporte a aspas ou interpolação.
// Se o arquivo não existir, silencia — .env é opcional.
func loadDotEnv(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		// Não sobrescreve env vars já definidas no shell
		if os.Getenv(k) == "" {
			_ = os.Setenv(k, v)
		}
	}
}
