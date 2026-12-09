package auth

import (
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/PassportGo/PassportGo/store"
)

const (
	SessionCookieName = "session"
	SessionTTL        = 24 * time.Hour
)

type SessionData struct {
	Email     string
	ExpiresAt time.Time
}

type SessionStore struct {
	mu       sync.RWMutex
	sessions map[string]SessionData
}

func NewSessionStore() *SessionStore {
	return &SessionStore{sessions: make(map[string]SessionData)}
}

// 32 bytes aleatórios, base64url → ~43 chars, impossível de adivinhar
func generateSessionID() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func (s *SessionStore) Create(email string) (string, error) {
	id, err := generateSessionID()
	if err != nil {
		return "", err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[id] = SessionData{
		Email:     email,
		ExpiresAt: time.Now().Add(SessionTTL),
	}
	return id, nil
}

// Get retorna a sessão se existir e não estiver expirada.
// Limpa lazy: sessão expirada é removida na hora.
func (s *SessionStore) Get(id string) (SessionData, bool) {
	s.mu.RLock()
	data, ok := s.sessions[id]
	s.mu.RUnlock()
	if !ok {
		return SessionData{}, false
	}
	if time.Now().After(data.ExpiresAt) {
		s.mu.Lock()
		delete(s.sessions, id)
		s.mu.Unlock()
		return SessionData{}, false
	}
	return data, true
}

func (s *SessionStore) Delete(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, id)
}

// Cleanup varre sessões expiradas. Chamado periodicamente pela main.
func (s *SessionStore) Cleanup() {
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, data := range s.sessions {
		if now.After(data.ExpiresAt) {
			delete(s.sessions, id)
		}
	}
}

var cookieSecure = os.Getenv("COOKIE_SECURE") == "true"

// Cookie flags - cada uma é defesa contra um ataque específico

// #nosec G124 -- Secure é configurável via COOKIE_SECURE; true obrigatório em produção
func SetSessionCookie(w http.ResponseWriter, id string) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    id, // ← USA o parâmetro
		Path:     "/",
		HttpOnly: true,
		Secure:   cookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(SessionTTL.Seconds()), // ← 86400 (positivo)
	})
}

// #nosec G124 -- Secure=false em dev (HTTP localhost). Em producao: HTTPS + Secure=true.
func ClearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    "", // ← vazio = limpar
		Path:     "/",
		HttpOnly: true,
		Secure:   cookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1, // ← negativo = deletar
	})
}

func CookieSecure() bool {
	return cookieSecure
}

// RequireAuth protege rotas: só passa se houver sessão válida.
// Se passar, injeta o user no context (auth.UserFromContext).
func RequireAuth(sessions *SessionStore, users store.UserStore) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie(SessionCookieName)
			if err != nil {
				http.Error(w, "nao autenticado", http.StatusUnauthorized)
				return
			}
			sess, ok := sessions.Get(cookie.Value)
			if !ok {
				ClearSessionCookie(w)
				http.Error(w, "sessao invalida", http.StatusUnauthorized)
				return
			}
			user, err := users.FindByEmail(r.Context(), sess.Email)
			if err != nil {
				// usuário deletado do store mas sessão viva → invalida
				sessions.Delete(cookie.Value)
				ClearSessionCookie(w)
				http.Error(w, "nao autenticado", http.StatusUnauthorized)
				return
			}
			user.PasswordHash = "" // higiene
			ctx := WithUser(r.Context(), &user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
