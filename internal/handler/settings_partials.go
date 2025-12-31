package handler

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/kemblesong/forecasts/internal/repository"
	"github.com/kemblesong/forecasts/internal/service"
	"github.com/kemblesong/forecasts/templates/partials/settings"
)

// SettingsPartialHandler handles settings-related partial requests using templ templates.
type SettingsPartialHandler struct {
	auth      *service.AuthService
	workspace *service.WorkspaceService
	config    *service.AppConfig
}

// NewSettingsPartialHandler creates a new SettingsPartialHandler.
func NewSettingsPartialHandler(authService *service.AuthService, workspaceService *service.WorkspaceService, config *service.AppConfig) *SettingsPartialHandler {
	return &SettingsPartialHandler{
		auth:      authService,
		workspace: workspaceService,
		config:    config,
	}
}

// getAuthenticatedUser returns the authenticated user or redirects to login.
func (h *SettingsPartialHandler) getAuthenticatedUser(w http.ResponseWriter, r *http.Request) (*repository.User, bool) {
	cookie, err := r.Cookie(h.config.CookieName)
	if err != nil {
		HXRedirect(w, "/login")
		return nil, false
	}

	user, err := h.auth.ValidateSession(r.Context(), cookie.Value)
	if err != nil {
		HXRedirect(w, "/login")
		return nil, false
	}

	return user, true
}

// SubmitProfile handles the profile form submission.
func (h *SettingsPartialHandler) SubmitProfile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	user, ok := h.getAuthenticatedUser(w, r)
	if !ok {
		return
	}

	name := strings.TrimSpace(r.FormValue("name"))
	if name == "" {
		Render(w, r, settings.ProfileFormContainer(user.Name, "Name is required", false))
		return
	}

	_, err := h.auth.UpdateUserName(r.Context(), user.ID, name)
	if err != nil {
		Render(w, r, settings.ProfileFormContainer(user.Name, "Failed to update profile", false))
		return
	}

	Render(w, r, settings.ProfileFormContainer(name, "Profile updated successfully", true))
}

// SubmitPassword handles the password change form submission.
func (h *SettingsPartialHandler) SubmitPassword(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	user, ok := h.getAuthenticatedUser(w, r)
	if !ok {
		return
	}

	currentPassword := r.FormValue("current_password")
	newPassword := r.FormValue("new_password")
	confirmPassword := r.FormValue("confirm_password")

	if currentPassword == "" || newPassword == "" || confirmPassword == "" {
		Render(w, r, settings.PasswordFormContainer("All fields are required", false))
		return
	}

	if len(newPassword) < 8 {
		Render(w, r, settings.PasswordFormContainer("New password must be at least 8 characters", false))
		return
	}

	if newPassword != confirmPassword {
		Render(w, r, settings.PasswordFormContainer("New passwords do not match", false))
		return
	}

	err := h.auth.ChangePassword(r.Context(), user.ID, currentPassword, newPassword)
	if err != nil {
		if err == service.ErrInvalidCredentials {
			Render(w, r, settings.PasswordFormContainer("Current password is incorrect", false))
			return
		}
		Render(w, r, settings.PasswordFormContainer("Failed to change password", false))
		return
	}

	Render(w, r, settings.PasswordFormContainer("Password changed successfully", true))
}

// SubmitWorkspaceName handles the workspace name form submission.
func (h *SettingsPartialHandler) SubmitWorkspaceName(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	user, ok := h.getAuthenticatedUser(w, r)
	if !ok {
		return
	}

	if user.Role != "owner" {
		HXRedirect(w, "/")
		return
	}

	name := strings.TrimSpace(r.FormValue("workspace_name"))
	if name == "" {
		Render(w, r, settings.WorkspaceNameFormContainer("", "Workspace name is required", false))
		return
	}

	_, err := h.workspace.UpdateWorkspaceName(r.Context(), user.WorkspaceID, user.ID, name)
	if err != nil {
		Render(w, r, settings.WorkspaceNameFormContainer(name, "Failed to update workspace name", false))
		return
	}

	Render(w, r, settings.WorkspaceNameFormContainer(name, "Workspace name updated successfully", true))
}

// SubmitRegenerateInviteCode handles the regenerate invite code form submission.
func (h *SettingsPartialHandler) SubmitRegenerateInviteCode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	user, ok := h.getAuthenticatedUser(w, r)
	if !ok {
		return
	}

	if user.Role != "owner" {
		HXRedirect(w, "/")
		return
	}

	workspace, err := h.workspace.RegenerateInviteCode(r.Context(), user.WorkspaceID, user.ID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	newInviteLink := fmt.Sprintf("%s/join?code=%s", getBaseURL(r), workspace.InviteCode)
	Render(w, r, settings.InviteLinkContainer(newInviteLink))
}

// SubmitRemoveMember handles the remove member form submission.
func (h *SettingsPartialHandler) SubmitRemoveMember(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	user, ok := h.getAuthenticatedUser(w, r)
	if !ok {
		return
	}

	if user.Role != "owner" {
		HXRedirect(w, "/")
		return
	}

	userIDStr := strings.TrimSpace(r.FormValue("user_id"))
	if userIDStr == "" {
		h.renderMembersWithError(w, r, user, "User ID is required")
		return
	}

	// Parse UUID
	var targetUserID pgtype.UUID
	err := targetUserID.Scan(userIDStr)
	if err != nil {
		h.renderMembersWithError(w, r, user, "Invalid user ID")
		return
	}

	err = h.workspace.RemoveUser(r.Context(), user.WorkspaceID, user.ID, targetUserID)
	if err != nil {
		h.renderMembersWithError(w, r, user, "Failed to remove user: "+err.Error())
		return
	}

	// Get updated user list
	users, err := h.workspace.GetWorkspaceUsers(r.Context(), user.WorkspaceID)
	if err != nil {
		h.renderMembersWithError(w, r, user, "Failed to reload members")
		return
	}

	Render(w, r, settings.MembersContainerWithMessage(users, user.ID, "User removed successfully", true))
}

// renderMembersWithError renders the members section with an error message.
func (h *SettingsPartialHandler) renderMembersWithError(w http.ResponseWriter, r *http.Request, user *repository.User, message string) {
	users, _ := h.workspace.GetWorkspaceUsers(r.Context(), user.WorkspaceID)
	Render(w, r, settings.MembersContainerWithMessage(users, user.ID, message, false))
}
