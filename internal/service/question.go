package service

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/kemblesong/forecasts/internal/repository"
)

var (
	ErrTitleRequired       = errors.New("title is required")
	ErrDescriptionRequired = errors.New("description is required")
	ErrDeadlineRequired    = errors.New("resolution deadline is required")
	ErrDeadlineInPast      = errors.New("resolution deadline must be in the future")
)

const (
	DefaultLiquidityParam = 100 // Fixed for MVP per PRD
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

	// Create with LMSR defaults: yes_shares=0, no_shares=0, liquidity_param=100
	// The database defaults handle yes_shares and no_shares
	question, err := s.queries.CreateQuestion(ctx, repository.CreateQuestionParams{
		WorkspaceID: workspaceID,
		Title:       title,
		Description: pgtype.Text{String: description, Valid: true},
		ResolutionDeadline: pgtype.Timestamptz{
			Time:  resolutionDeadline,
			Valid: true,
		},
		LiquidityParam: pgtype.Numeric{
			Int:   big.NewInt(DefaultLiquidityParam),
			Exp:   0,
			NaN:   false,
			Valid: true,
		},
		CreatedBy: createdBy,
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
