package handler

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/kemblesong/forecasts/internal/repository"
	"github.com/kemblesong/forecasts/internal/service"
	"github.com/kemblesong/forecasts/templates/pages"
	questionpages "github.com/kemblesong/forecasts/templates/pages/questions"
	workspacepages "github.com/kemblesong/forecasts/templates/pages/workspace"
)

// PageHandler handles page requests using templ templates.
type PageHandler struct {
	auth       *service.AuthService
	workspace  *service.WorkspaceService
	question   *service.QuestionService
	resolution *service.ResolutionService
	queries    *repository.Queries
	config     *service.AppConfig
}

// NewPageHandler creates a new PageHandler.
func NewPageHandler(auth *service.AuthService, workspace *service.WorkspaceService, question *service.QuestionService, resolution *service.ResolutionService, queries *repository.Queries, config *service.AppConfig) *PageHandler {
	return &PageHandler{
		auth:       auth,
		workspace:  workspace,
		question:   question,
		resolution: resolution,
		queries:    queries,
		config:     config,
	}
}

// isAuthenticated checks if the user is authenticated and redirects if so.
// Returns true if already authenticated (and redirected).
func (h *PageHandler) isAuthenticated(w http.ResponseWriter, r *http.Request) bool {
	cookie, err := r.Cookie(h.config.CookieName)
	if err == nil {
		if _, err := h.auth.ValidateSession(r.Context(), cookie.Value); err == nil {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return true
		}
	}
	return false
}

// Login renders the login page.
func (h *PageHandler) Login(w http.ResponseWriter, r *http.Request) {
	if h.isAuthenticated(w, r) {
		return
	}
	Render(w, r, pages.Login())
}

// Signup renders the signup page.
func (h *PageHandler) Signup(w http.ResponseWriter, r *http.Request) {
	if h.isAuthenticated(w, r) {
		return
	}
	Render(w, r, pages.Signup())
}

// Join renders the join workspace page.
func (h *PageHandler) Join(w http.ResponseWriter, r *http.Request) {
	if h.isAuthenticated(w, r) {
		return
	}
	inviteCode := r.URL.Query().Get("code")
	Render(w, r, pages.Join(inviteCode))
}

// getAuthenticatedUser returns the authenticated user or redirects to login.
// Returns the user and true if authenticated, nil and false otherwise.
func (h *PageHandler) getAuthenticatedUser(w http.ResponseWriter, r *http.Request) (*repository.User, bool) {
	cookie, err := r.Cookie(h.config.CookieName)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return nil, false
	}

	user, err := h.auth.ValidateSession(r.Context(), cookie.Value)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return nil, false
	}

	return user, true
}

// Index renders the dashboard page.
func (h *PageHandler) Index(w http.ResponseWriter, r *http.Request) {
	user, ok := h.getAuthenticatedUser(w, r)
	if !ok {
		return
	}

	liveQuestions, err := h.question.ListLiveQuestions(r.Context(), user.WorkspaceID)
	if err != nil {
		liveQuestions = []service.QuestionWithProbability{}
	}

	resolvedQuestions, err := h.question.ListResolvedQuestions(r.Context(), user.WorkspaceID, 10)
	if err != nil {
		resolvedQuestions = []service.ResolvedQuestionWithProbability{}
	}

	Render(w, r, pages.Index(user, liveQuestions, resolvedQuestions))
}

// Settings renders the user settings page.
func (h *PageHandler) Settings(w http.ResponseWriter, r *http.Request) {
	user, ok := h.getAuthenticatedUser(w, r)
	if !ok {
		return
	}

	Render(w, r, pages.Settings(user))
}

// WorkspaceSettings renders the workspace settings page.
func (h *PageHandler) WorkspaceSettings(w http.ResponseWriter, r *http.Request) {
	user, ok := h.getAuthenticatedUser(w, r)
	if !ok {
		return
	}

	// Only owners can access workspace settings
	if user.Role != "owner" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	workspace, err := h.workspace.GetWorkspaceByID(r.Context(), user.WorkspaceID)
	if err != nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	users, err := h.workspace.GetWorkspaceUsers(r.Context(), user.WorkspaceID)
	if err != nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	// Build invite link
	inviteLink := fmt.Sprintf("%s/join?code=%s", getBaseURL(r), workspace.InviteCode)

	Render(w, r, workspacepages.Settings(user, workspace, users, inviteLink, user.ID))
}

// getBaseURL returns the base URL for the request.
func getBaseURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	if proto := r.Header.Get("X-Forwarded-Proto"); proto != "" {
		scheme = proto
	}
	return fmt.Sprintf("%s://%s", scheme, r.Host)
}

// NewQuestion renders the create new question page.
func (h *PageHandler) NewQuestion(w http.ResponseWriter, r *http.Request) {
	user, ok := h.getAuthenticatedUser(w, r)
	if !ok {
		return
	}

	Render(w, r, questionpages.New(user))
}

// ViewQuestion renders the question detail page.
func (h *PageHandler) ViewQuestion(w http.ResponseWriter, r *http.Request) {
	user, ok := h.getAuthenticatedUser(w, r)
	if !ok {
		return
	}

	questionID := chi.URLParam(r, "id")

	// Get question details
	question, err := h.question.GetQuestionByID(r.Context(), parseUUID(questionID))
	if err != nil {
		Render(w, r, questionpages.ViewNotFound(user))
		return
	}

	// Get probability as percentage
	yesPct := int(numericToFloat64(question.CurrentProbability))
	noPct := 100 - yesPct

	// Get pulse updates for research timeline
	pulseUpdates, _ := h.queries.ListPulseUpdatesByQuestion(r.Context(), repository.ListPulseUpdatesByQuestionParams{
		QuestionID: question.ID,
		Limit:      50,
	})

	// Check if user can resolve this question
	canResolve := h.resolution.CanUserResolve(user, question)

	// Check if user can close this question
	canClose := h.question.CanUserClose(user, question)

	data := questionpages.ViewData{
		User:         user,
		Question:     question,
		QuestionID:   questionID,
		YesPct:       yesPct,
		NoPct:        noPct,
		PulseUpdates: pulseUpdates,
		CanResolve:   canResolve,
		CanClose:     canClose,
	}

	Render(w, r, questionpages.View(data))
}

// parseUUID parses a string into a pgtype.UUID.
func parseUUID(s string) pgtype.UUID {
	var uuid pgtype.UUID
	uuid.Scan(s)
	return uuid
}

// numericToFloat64 converts a pgtype.Numeric to float64.
func numericToFloat64(n pgtype.Numeric) float64 {
	if !n.Valid {
		return 0
	}
	f, err := n.Float64Value()
	if err != nil {
		return 0
	}
	return f.Float64
}

// MyQuestions renders the user's created questions page.
func (h *PageHandler) MyQuestions(w http.ResponseWriter, r *http.Request) {
	user, ok := h.getAuthenticatedUser(w, r)
	if !ok {
		return
	}

	questions, err := h.question.ListQuestionsByCreator(r.Context(), user.ID)
	if err != nil {
		questions = []service.MyQuestionWithProbability{}
	}

	Render(w, r, questionpages.MyQuestions(user, questions))
}
