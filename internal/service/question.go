package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/kemblesong/forecasts/internal/repository"
)

var (
	ErrTitleRequired        = errors.New("title is required")
	ErrDescriptionRequired  = errors.New("description is required")
	ErrDeadlineRequired     = errors.New("resolution deadline is required")
	ErrDeadlineInPast       = errors.New("resolution deadline must be in the future")
	ErrNotAuthorizedToClose = errors.New("only the creator or workspace owner can close this question")
	ErrQuestionNotOpen      = errors.New("only open questions can be closed")
)

type QuestionService struct {
	queries *repository.Queries
}

func NewQuestionService(q *repository.Queries) *QuestionService {
	return &QuestionService{queries: q}
}

// CreateQuestion creates a new prediction question with validation
func (s *QuestionService) CreateQuestion(
	ctx context.Context,
	workspaceID pgtype.UUID,
	createdBy pgtype.UUID,
	title string,
	description string,
	resolutionDeadline time.Time,
	updateInterval string,
) (*repository.Question, error) {
	// Validation
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, ErrTitleRequired
	}

	description = strings.TrimSpace(description)
	if description == "" {
		return nil, ErrDescriptionRequired
	}

	if resolutionDeadline.IsZero() {
		return nil, ErrDeadlineRequired
	}

	if resolutionDeadline.Before(time.Now()) {
		return nil, ErrDeadlineInPast
	}

	// Default update interval if not provided
	if updateInterval == "" {
		updateInterval = "hourly"
	}

	question, err := s.queries.CreateQuestion(ctx, repository.CreateQuestionParams{
		WorkspaceID: workspaceID,
		Title:       title,
		Description: pgtype.Text{String: description, Valid: true},
		ResolutionDeadline: pgtype.Timestamptz{
			Time:  resolutionDeadline,
			Valid: true,
		},
		CreatedBy:      createdBy,
		UpdateInterval: pgtype.Text{String: updateInterval, Valid: true},
	})
	if err != nil {
		return nil, err
	}

	return &question, nil
}

// ListOpenQuestions returns all open questions for a workspace
func (s *QuestionService) ListOpenQuestions(ctx context.Context, workspaceID pgtype.UUID) ([]repository.Question, error) {
	return s.queries.ListQuestionsByStatus(ctx, repository.ListQuestionsByStatusParams{
		WorkspaceID: workspaceID,
		Status:      "open",
	})
}

// GetQuestionByID returns a single question by ID
func (s *QuestionService) GetQuestionByID(ctx context.Context, questionID pgtype.UUID) (*repository.Question, error) {
	question, err := s.queries.GetQuestionByID(ctx, questionID)
	if err != nil {
		return nil, err
	}
	return &question, nil
}

// QuestionWithProbability extends a question with creator name
type QuestionWithProbability struct {
	repository.ListLiveQuestionsRow
}

// ResolvedQuestionWithProbability extends a resolved question with creator name
type ResolvedQuestionWithProbability struct {
	repository.ListResolvedQuestionsRow
}

// numericToFloat64 converts pgtype.Numeric to float64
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

// ListLiveQuestions returns open and closed questions with probabilities
func (s *QuestionService) ListLiveQuestions(ctx context.Context, workspaceID pgtype.UUID) ([]QuestionWithProbability, error) {
	rows, err := s.queries.ListLiveQuestions(ctx, workspaceID)
	if err != nil {
		return nil, err
	}

	results := make([]QuestionWithProbability, len(rows))
	for i, row := range rows {
		results[i] = QuestionWithProbability{
			ListLiveQuestionsRow: row,
		}
	}
	return results, nil
}

// ListResolvedQuestions returns recently resolved questions
func (s *QuestionService) ListResolvedQuestions(ctx context.Context, workspaceID pgtype.UUID, limit int32) ([]ResolvedQuestionWithProbability, error) {
	rows, err := s.queries.ListResolvedQuestions(ctx, repository.ListResolvedQuestionsParams{
		WorkspaceID: workspaceID,
		Limit:       limit,
	})
	if err != nil {
		return nil, err
	}

	results := make([]ResolvedQuestionWithProbability, len(rows))
	for i, row := range rows {
		results[i] = ResolvedQuestionWithProbability{
			ListResolvedQuestionsRow: row,
		}
	}
	return results, nil
}

// MyQuestionWithProbability extends a question for the My Questions page
type MyQuestionWithProbability struct {
	repository.ListQuestionsByCreatorRow
}

// ListQuestionsByCreator returns all questions created by a user
func (s *QuestionService) ListQuestionsByCreator(ctx context.Context, userID pgtype.UUID) ([]MyQuestionWithProbability, error) {
	rows, err := s.queries.ListQuestionsByCreator(ctx, userID)
	if err != nil {
		return nil, err
	}

	results := make([]MyQuestionWithProbability, len(rows))
	for i, row := range rows {
		results[i] = MyQuestionWithProbability{
			ListQuestionsByCreatorRow: row,
		}
	}
	return results, nil
}

// CloseQuestion closes an open question, stopping AI research updates
func (s *QuestionService) CloseQuestion(ctx context.Context, user *repository.User, questionID pgtype.UUID) error {
	question, err := s.queries.GetQuestionByID(ctx, questionID)
	if err != nil {
		return err
	}

	if !s.CanUserClose(user, &question) {
		return ErrNotAuthorizedToClose
	}

	if question.Status != "open" {
		return ErrQuestionNotOpen
	}

	return s.queries.CloseQuestion(ctx, questionID)
}

// CanUserClose checks if a user can close a specific question
func (s *QuestionService) CanUserClose(user *repository.User, question *repository.Question) bool {
	if question.Status != "open" {
		return false
	}
	isCreator := question.CreatedBy == user.ID
	isOwner := user.Role == "owner"
	return isCreator || isOwner
}
