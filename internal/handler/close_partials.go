package handler

import (
	"fmt"
	"net/http"

	"github.com/kemblesong/forecasts/internal/repository"
	"github.com/kemblesong/forecasts/internal/service"
	"github.com/kemblesong/forecasts/templates/partials/close"
)

// ClosePartialHandler handles close-related partial requests.
type ClosePartialHandler struct {
	auth     *service.AuthService
	question *service.QuestionService
	config   *service.AppConfig
}

// NewClosePartialHandler creates a new ClosePartialHandler.
func NewClosePartialHandler(
	authService *service.AuthService,
	questionService *service.QuestionService,
	config *service.AppConfig,
) *ClosePartialHandler {
	return &ClosePartialHandler{
		auth:     authService,
		question: questionService,
		config:   config,
	}
}

// getUser retrieves the authenticated user from the request.
func (h *ClosePartialHandler) getUser(r *http.Request) (*repository.User, error) {
	cookie, err := r.Cookie(h.config.CookieName)
	if err != nil {
		return nil, err
	}
	return h.auth.ValidateSession(r.Context(), cookie.Value)
}

// CloseModal handles GET requests to display the close confirmation modal.
func (h *ClosePartialHandler) CloseModal(w http.ResponseWriter, r *http.Request) {
	user, err := h.getUser(r)
	if err != nil {
		HXRedirect(w, "/login")
		return
	}

	questionID := r.URL.Query().Get("question_id")

	question, err := h.question.GetQuestionByID(r.Context(), parseUUID(questionID))
	if err != nil {
		Render(w, r, close.CloseError("Question not found"))
		return
	}

	if !h.question.CanUserClose(user, question) {
		Render(w, r, close.CloseError("You are not authorized to close this question"))
		return
	}

	data := close.CloseModalData{
		QuestionID:    questionID,
		QuestionTitle: question.Title,
	}

	Render(w, r, close.CloseModal(data))
}

// SubmitClose handles POST requests to execute close.
func (h *ClosePartialHandler) SubmitClose(w http.ResponseWriter, r *http.Request) {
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

	err = h.question.CloseQuestion(r.Context(), user, parseUUID(questionID))
	if err != nil {
		Render(w, r, close.CloseError(err.Error()))
		return
	}

	HXRedirect(w, fmt.Sprintf("/questions/%s", questionID))
}
