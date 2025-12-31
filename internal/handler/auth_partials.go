package handler

import (
	"net/http"
	"strings"

	"github.com/kemblesong/forecasts/internal/service"
	"github.com/kemblesong/forecasts/templates/partials/auth"
)

// AuthPartialHandler handles auth-related partial requests using templ templates.
type AuthPartialHandler struct {
	auth      *service.AuthService
	workspace *service.WorkspaceService
	config    *service.AppConfig
}

// NewAuthPartialHandler creates a new AuthPartialHandler.
func NewAuthPartialHandler(authService *service.AuthService, workspaceService *service.WorkspaceService, config *service.AppConfig) *AuthPartialHandler {
	return &AuthPartialHandler{
		auth:      authService,
		workspace: workspaceService,
		config:    config,
	}
}

// setSessionCookie sets the session cookie.
func (h *AuthPartialHandler) setSessionCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     h.config.CookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   h.config.CookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(h.config.SessionDuration.Seconds()),
	})
}

// SubmitLogin handles the login form submission.
func (h *AuthPartialHandler) SubmitLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	email := r.FormValue("email")
	password := r.FormValue("password")

	session, err := h.auth.Login(r.Context(), email, password)
	if err != nil {
		Render(w, r, auth.LoginFormContainer("Invalid email or password"))
		return
	}

	h.setSessionCookie(w, session.Token)
	HXRedirect(w, "/")
}

// SubmitSignup handles the signup form submission.
func (h *AuthPartialHandler) SubmitSignup(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	workspaceName := strings.TrimSpace(r.FormValue("workspace_name"))
	name := strings.TrimSpace(r.FormValue("name"))
	email := strings.TrimSpace(r.FormValue("email"))
	password := r.FormValue("password")

	if workspaceName == "" || name == "" || email == "" || password == "" {
		Render(w, r, auth.SignupFormContainer("All fields are required"))
		return
	}

	if len(password) < 8 {
		Render(w, r, auth.SignupFormContainer("Password must be at least 8 characters"))
		return
	}

	_, _, session, err := h.workspace.CreateWithOwner(r.Context(), workspaceName, email, password, name)
	if err != nil {
		errMsg := "Something went wrong. Please try again."
		if strings.Contains(err.Error(), "duplicate") || strings.Contains(err.Error(), "unique") {
			errMsg = "Email already registered"
		}
		Render(w, r, auth.SignupFormContainer(errMsg))
		return
	}

	h.setSessionCookie(w, session.Token)
	HXRedirect(w, "/")
}

// SubmitJoin handles the join workspace form submission.
func (h *AuthPartialHandler) SubmitJoin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	inviteCode := strings.ToUpper(strings.TrimSpace(r.FormValue("invite_code")))
	name := strings.TrimSpace(r.FormValue("name"))
	email := strings.TrimSpace(r.FormValue("email"))
	password := r.FormValue("password")

	if inviteCode == "" || name == "" || email == "" || password == "" {
		Render(w, r, auth.JoinFormContainer(inviteCode, "All fields are required"))
		return
	}

	if len(password) < 8 {
		Render(w, r, auth.JoinFormContainer(inviteCode, "Password must be at least 8 characters"))
		return
	}

	_, _, session, err := h.workspace.JoinByInviteCode(r.Context(), inviteCode, email, password, name)
	if err != nil {
		errMsg := "Something went wrong. Please try again."
		if err == service.ErrInvalidInviteCode {
			errMsg = "Invalid invite code"
		} else if strings.Contains(err.Error(), "duplicate") || strings.Contains(err.Error(), "unique") {
			errMsg = "Email already registered"
		}
		Render(w, r, auth.JoinFormContainer(inviteCode, errMsg))
		return
	}

	h.setSessionCookie(w, session.Token)
	HXRedirect(w, "/")
}
