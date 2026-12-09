package gin

import (
	"net/http"

	"github.com/PassportGo/PassportGo/passport"

	"github.com/gin-gonic/gin"
)

// wrap converte http.Handler → gin.HandlerFunc, copiando path params
// (PathValue) para o request, para que handlers que usam r.PathValue("provider")
// funcionem via Gin.
func wrap(h http.Handler) gin.HandlerFunc {
	return func(c *gin.Context) {
		for _, p := range c.Params {
			c.Request.SetPathValue(p.Key, p.Value)
		}
		h.ServeHTTP(c.Writer, c.Request)
	}
}

// ── Handlers prontos para o Gin ────────────────────────────────

func Register(app *passport.App) gin.HandlerFunc {
	return wrap(app.Register())
}

func Login(app *passport.App) gin.HandlerFunc {
	return wrap(app.Login())
}

func Logout(app *passport.App) gin.HandlerFunc {
	return wrap(app.Logout())
}

func OAuthBegin(app *passport.App) gin.HandlerFunc {
	return wrap(app.OAuthBegin())
}

func OAuthCallback(app *passport.App, redirectTo string) gin.HandlerFunc {
	return wrap(app.OAuthCallback(redirectTo))
}

func BlueskyBegin(app *passport.App) gin.HandlerFunc {
	return wrap(app.BlueskyBegin())
}

func BlueskyCallback(app *passport.App, redirectTo string) gin.HandlerFunc {
	return wrap(app.BlueskyCallback(redirectTo))
}

func ClientMetadata(app *passport.App, baseURL string) gin.HandlerFunc {
	return wrap(app.ClientMetadata(baseURL))
}

// ── Middleware nativo Gin ──────────────────────────────────────

// RequireAuth protege rotas no Gin. Rejeita com 401 se não autenticado.
// Em caso de sucesso, injeta o usuário no contexto do request para que
// CurrentUser(c, app) o encontre.
func RequireAuth(app *passport.App) gin.HandlerFunc {
	mw := app.RequireAuth()
	return func(c *gin.Context) {
		passed := false
		mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			passed = true
			c.Request = r
		})).ServeHTTP(c.Writer, c.Request)

		if !passed {
			c.Abort()
			return
		}
		c.Next()
	}
}

// ── Helper tipado ──────────────────────────────────────────────

// CurrentUser resolve o usuário autenticado a partir do cookie de sessão.
// Retorna passport.ErrNotAuthenticated se não houver sessão válida.
func CurrentUser(c *gin.Context, app *passport.App) (*passport.User, error) {
	return app.CurrentUser(c.Request)
}
