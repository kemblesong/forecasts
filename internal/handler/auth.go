package handler

import (
	"net/http"

	"github.com/kemblesong/forecasts/internal/service"
)

type AuthHandler struct {
	authService *service.AuthService
	cookieName  string
}

func NewAuthHandler(auth *service.AuthService, cookieName string) *AuthHandler {
	return &AuthHandler{
		authService: auth,
		cookieName:  cookieName,
	}
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(h.cookieName)
	if err == nil {
		_ = h.authService.Logout(r.Context(), cookie.Value)
	}

	http.SetCookie(w, &http.Cookie{
		Name:     h.cookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
	})

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
