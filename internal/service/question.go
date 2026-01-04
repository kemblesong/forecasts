package service

import (
	"context"
	"errors"
	"math"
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
	// Default to market mode for now (UI doesn't support pulse mode selection yet)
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
		Mode:      "market",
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

// QuestionWithPrice extends a question with calculated LMSR prices and creator name
type QuestionWithPrice struct {
	repository.ListLiveQuestionsRow
	YesPrice float64
	NoPrice  float64
}

// ResolvedQuestionWithPrice extends a resolved question with calculated prices and creator name
type ResolvedQuestionWithPrice struct {
	repository.ListResolvedQuestionsRow
	YesPrice float64
	NoPrice  float64
}

// CalculateYesPrice computes YES probability using LMSR formula
// P(yes) = e^(q_yes/b) / (e^(q_yes/b) + e^(q_no/b))
func CalculateYesPrice(yesShares, noShares, liquidityParam float64) float64 {
	if liquidityParam == 0 {
		return 0.5
	}
	expYes := math.Exp(yesShares / liquidityParam)
	expNo := math.Exp(noShares / liquidityParam)
	return expYes / (expYes + expNo)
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

// ListLiveQuestions returns open and closed questions with calculated prices
func (s *QuestionService) ListLiveQuestions(ctx context.Context, workspaceID pgtype.UUID) ([]QuestionWithPrice, error) {
	rows, err := s.queries.ListLiveQuestions(ctx, workspaceID)
	if err != nil {
		return nil, err
	}

	results := make([]QuestionWithPrice, len(rows))
	for i, row := range rows {
		yesShares := numericToFloat64(row.YesShares)
		noShares := numericToFloat64(row.NoShares)
		b := numericToFloat64(row.LiquidityParam)

		yesPrice := CalculateYesPrice(yesShares, noShares, b)

		results[i] = QuestionWithPrice{
			ListLiveQuestionsRow: row,
			YesPrice:             yesPrice,
			NoPrice:              1 - yesPrice,
		}
	}
	return results, nil
}

// ListResolvedQuestions returns recently resolved questions with calculated prices
func (s *QuestionService) ListResolvedQuestions(ctx context.Context, workspaceID pgtype.UUID, limit int32) ([]ResolvedQuestionWithPrice, error) {
	rows, err := s.queries.ListResolvedQuestions(ctx, repository.ListResolvedQuestionsParams{
		WorkspaceID: workspaceID,
		Limit:       limit,
	})
	if err != nil {
		return nil, err
	}

	results := make([]ResolvedQuestionWithPrice, len(rows))
	for i, row := range rows {
		yesShares := numericToFloat64(row.YesShares)
		noShares := numericToFloat64(row.NoShares)
		b := numericToFloat64(row.LiquidityParam)

		yesPrice := CalculateYesPrice(yesShares, noShares, b)

		results[i] = ResolvedQuestionWithPrice{
			ListResolvedQuestionsRow: row,
			YesPrice:                 yesPrice,
			NoPrice:                  1 - yesPrice,
		}
	}
	return results, nil
}

// MyQuestionWithPrice extends a question with calculated prices for the My Questions page
type MyQuestionWithPrice struct {
	repository.ListQuestionsByCreatorRow
	YesPrice float64
	NoPrice  float64
}

// ListQuestionsByCreator returns all questions created by a user with calculated prices
func (s *QuestionService) ListQuestionsByCreator(ctx context.Context, userID pgtype.UUID) ([]MyQuestionWithPrice, error) {
	rows, err := s.queries.ListQuestionsByCreator(ctx, userID)
	if err != nil {
		return nil, err
	}

	results := make([]MyQuestionWithPrice, len(rows))
	for i, row := range rows {
		yesShares := numericToFloat64(row.YesShares)
		noShares := numericToFloat64(row.NoShares)
		b := numericToFloat64(row.LiquidityParam)

		yesPrice := CalculateYesPrice(yesShares, noShares, b)

		results[i] = MyQuestionWithPrice{
			ListQuestionsByCreatorRow: row,
			YesPrice:                  yesPrice,
			NoPrice:                   1 - yesPrice,
		}
	}
	return results, nil
}
