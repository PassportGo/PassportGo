package handlers

import (
	"net/http"

	"PassportGo-v2/auth"
)

type LogoutHandler struct {
	Sessions *auth.SessionStore
}

func (h LogoutHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(auth.SessionCookieName); err == nil {
		h.Sessions.Delete(cookie.Value) // destrói no servidor
	}
	auth.ClearSessionCookie(w)          // e no cliente
	w.WriteHeader(http.StatusNoContent) // 204
}
