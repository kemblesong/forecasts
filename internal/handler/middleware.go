package handler

import (
	"context"
	"net/http"

	"github.com/kemblesong/forecasts/internal/repository"
	"github.com/kemblesong/forecasts/internal/service"
)

type contextKey string

const UserContextKey contextKey = "user"

type AuthMiddleware struct {
	authService *service.AuthService
	cookieName  string
}

func NewAuthMiddleware(auth *service.AuthService, cookieName string) *AuthMiddleware {
	return &AuthMiddleware{
		authService: auth,
		cookieName:  cookieName,
	}
}

// RequireAuth redirects to login if not authenticated
func (m *AuthMiddleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(m.cookieName)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		user, err := m.authService.ValidateSession(r.Context(), cookie.Value)
		if err != nil {
			http.SetCookie(w, &http.Cookie{
				Name:     m.cookieName,
				Value:    "",
				Path:     "/",
				MaxAge:   -1,
				HttpOnly: true,
			})
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		ctx := context.WithValue(r.Context(), UserContextKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// OptionalAuth populates user context if authenticated
func (m *AuthMiddleware) OptionalAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(m.cookieName)
		if err == nil {
			if user, err := m.authService.ValidateSession(r.Context(), cookie.Value); err == nil {
				ctx := context.WithValue(r.Context(), UserContextKey, user)
				r = r.WithContext(ctx)
			}
		}
		next.ServeHTTP(w, r)
	})
}

// GetUser extracts user from context
func GetUser(ctx context.Context) *repository.User {
	user, ok := ctx.Value(UserContextKey).(*repository.User)
	if !ok {
		return nil
	}
	return user
}
