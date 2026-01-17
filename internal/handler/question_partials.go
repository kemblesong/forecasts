package handler

import (
	"net/http"
	"strings"
	"time"

	"github.com/kemblesong/forecasts/internal/service"
	questionspartials "github.com/kemblesong/forecasts/templates/partials/questions"
)

// QuestionPartialHandler handles question-related partial requests using templ templates.
type QuestionPartialHandler struct {
	auth     *service.AuthService
	question *service.QuestionService
	config   *service.AppConfig
}

// NewQuestionPartialHandler creates a new QuestionPartialHandler.
func NewQuestionPartialHandler(authService *service.AuthService, questionService *service.QuestionService, config *service.AppConfig) *QuestionPartialHandler {
	return &QuestionPartialHandler{
		auth:     authService,
		question: questionService,
		config:   config,
	}
}

// SubmitCreateQuestion handles form submission for creating a new question.
func (h *QuestionPartialHandler) SubmitCreateQuestion(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	// Authenticate user
	cookie, err := r.Cookie(h.config.CookieName)
	if err != nil {
		HXRedirect(w, "/login")
		return
	}

	user, err := h.auth.ValidateSession(r.Context(), cookie.Value)
	if err != nil {
		HXRedirect(w, "/login")
		return
	}

	// Get form values
	title := strings.TrimSpace(r.FormValue("title"))
	description := strings.TrimSpace(r.FormValue("description"))
	deadlineStr := r.FormValue("resolution_deadline")
	updateInterval := r.FormValue("update_interval")

	// Default update interval
	if updateInterval == "" {
		updateInterval = "hourly"
	}

	// Parse deadline
	deadline, err := time.Parse("2006-01-02T15:04", deadlineStr)
	if err != nil {
		Render(w, r, questionspartials.CreateQuestionFormContainer(title, description, deadlineStr, updateInterval, "Invalid deadline format"))
		return
	}

	// Create question
	_, err = h.question.CreateQuestion(
		r.Context(),
		user.WorkspaceID,
		user.ID,
		title,
		description,
		deadline,
		updateInterval,
	)
	if err != nil {
		Render(w, r, questionspartials.CreateQuestionFormContainer(title, description, deadlineStr, updateInterval, err.Error()))
		return
	}

	// Redirect to home on success
	HXRedirect(w, "/")
}
