package handler

import (
	"fmt"
	"net/http"

	"github.com/kemblesong/forecasts/internal/repository"
	"github.com/kemblesong/forecasts/internal/service"
	"github.com/kemblesong/forecasts/templates/partials/resolution"
)

// ResolutionPartialHandler handles resolution-related partial requests.
type ResolutionPartialHandler struct {
	auth       *service.AuthService
	resolution *service.ResolutionService
	question   *service.QuestionService
	config     *service.AppConfig
}

// NewResolutionPartialHandler creates a new ResolutionPartialHandler.
func NewResolutionPartialHandler(
	authService *service.AuthService,
	resolutionService *service.ResolutionService,
	questionService *service.QuestionService,
	config *service.AppConfig,
) *ResolutionPartialHandler {
	return &ResolutionPartialHandler{
		auth:       authService,
		resolution: resolutionService,
		question:   questionService,
		config:     config,
	}
}

// getUser retrieves the authenticated user from the request.
func (h *ResolutionPartialHandler) getUser(r *http.Request) (*repository.User, error) {
	cookie, err := r.Cookie(h.config.CookieName)
	if err != nil {
		return nil, err
	}
	return h.auth.ValidateSession(r.Context(), cookie.Value)
}

// ResolveModal handles GET requests to display the resolution confirmation modal.
func (h *ResolutionPartialHandler) ResolveModal(w http.ResponseWriter, r *http.Request) {
	user, err := h.getUser(r)
	if err != nil {
		HXRedirect(w, "/login")
		return
	}

	questionID := r.URL.Query().Get("question_id")
	outcome := r.URL.Query().Get("outcome")

	if outcome != "yes" && outcome != "no" {
		Render(w, r, resolution.ResolveError("Invalid outcome"))
		return
	}

	question, err := h.question.GetQuestionByID(r.Context(), parseUUID(questionID))
	if err != nil {
		Render(w, r, resolution.ResolveError("Question not found"))
		return
	}

	if !h.resolution.CanUserResolve(user, question) {
		Render(w, r, resolution.ResolveError("You are not authorized to resolve this question"))
		return
	}

	data := resolution.ResolveModalData{
		QuestionID:    questionID,
		Outcome:       outcome,
		QuestionTitle: question.Title,
	}

	Render(w, r, resolution.ResolveModal(data))
}

// SubmitResolve handles POST requests to execute resolution.
func (h *ResolutionPartialHandler) SubmitResolve(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	user, err := h.getUser(r)
	if err != nil {
		HXRedirect(w, "/login")
		return
	}

	questionID := r.FormValue("question_id")
	outcome := r.FormValue("outcome")

	_, err = h.resolution.ResolveQuestion(r.Context(), user, parseUUID(questionID), outcome)
	if err != nil {
		Render(w, r, resolution.ResolveError(err.Error()))
		return
	}

	HXRedirect(w, fmt.Sprintf("/questions/%s", questionID))
}
