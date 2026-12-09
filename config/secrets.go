package config

import (
	"os"
	"path/filepath"
	"strings"
)

// LoadSecretsFromFiles carrega secrets do Docker (/run/secrets/) ou do dev local (./secrets/).
// Popula as env vars correspondentes pra que os.Getenv funcione em todo o resto do código.
// Se a env var já estiver setada (ex: dev com PowerShell), NÃO sobrescreve.
func LoadSecretsFromFiles() { // ← MANTÉM INTACTO
	for _, dir := range []string{"/run/secrets", "./secrets"} {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			name := strings.ToUpper(strings.TrimSuffix(e.Name(), ".txt"))
			if os.Getenv(name) != "" {
				continue
			}

			// #nosec G304 -- dir é fixo (/run/secrets ou ./secrets) e name vem de
			// os.ReadDir; nenhum input do usuário chega aqui.
			data, err := os.ReadFile(filepath.Join(dir, e.Name()))
			if err != nil {
				continue
			}
			_ = os.Setenv(name, strings.TrimSpace(string(data)))
		}
	}
}

// ─────────────────────────────────────────────────────────
// NOVAS FUNÇÕES — adicionadas no fim do arquivo
// ─────────────────────────────────────────────────────────

// BaseURL retorna a base das URLs OAuth.
// Prioridade:
//  1. OAUTH_BASE_URL (explícito — dev ou prod)
//  2. https://<FLY_APP_NAME>.fly.dev (detectado automaticamente no Fly)
//  3. http://127.0.0.1:7000 (default dev)
func BaseURL() string {
	if base := os.Getenv("OAUTH_BASE_URL"); base != "" {
		return strings.TrimSuffix(base, "/")
	}
	if app := os.Getenv("FLY_APP_NAME"); app != "" {
		return "https://" + app + ".fly.dev"
	}
	return "http://127.0.0.1:7000"
}

// IsProd retorna true se estivermos em produção (HTTPS).
func IsProd() bool {
	return strings.HasPrefix(BaseURL(), "https://")
}

// IsOnFly retorna true se estivermos rodando no Fly.io.
// FLY_APP_NAME é setado automaticamente pelo Fly.
func IsOnFly() bool {
	return os.Getenv("FLY_APP_NAME") != ""
}
