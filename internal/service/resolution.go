package service

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kemblesong/forecasts/internal/repository"
)

var (
	ErrNotAuthorizedToResolve  = errors.New("only the creator or workspace owner can resolve this question")
	ErrQuestionNotClosed       = errors.New("question must be closed before resolving")
	ErrQuestionAlreadyResolved = errors.New("question is already resolved")
	ErrInvalidOutcome          = errors.New("outcome must be 'yes' or 'no'")
	ErrQuestionNotFound        = errors.New("question not found")
)

type ResolutionService struct {
	pool    *pgxpool.Pool
	queries *repository.Queries
}

func NewResolutionService(pool *pgxpool.Pool, q *repository.Queries) *ResolutionService {
	return &ResolutionService{
		pool:    pool,
		queries: q,
	}
}

// ResolutionResult contains the result of a resolution
type ResolutionResult struct {
	Question repository.Question
}

// ResolveQuestion resolves a question (no payouts in research mode)
func (s *ResolutionService) ResolveQuestion(ctx context.Context, user *repository.User, questionID pgtype.UUID, outcome string) (*ResolutionResult, error) {
	// Validate outcome
	if outcome != "yes" && outcome != "no" {
		return nil, ErrInvalidOutcome
	}

	var result ResolutionResult

	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		qtx := s.queries.WithTx(tx)

		// 1. Get question and validate
		question, err := qtx.GetQuestionByID(ctx, questionID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrQuestionNotFound
			}
			return err
		}

		// 2. Check authorization: must be creator OR workspace owner
		isCreator := question.CreatedBy == user.ID
		isOwner := user.Role == "owner"
		if !isCreator && !isOwner {
			return ErrNotAuthorizedToResolve
		}

		// 3. Check question status (must be closed, not open or already resolved)
		if question.Status == "resolved" {
			return ErrQuestionAlreadyResolved
		}
		if question.Status == "open" {
			return ErrQuestionNotClosed
		}

		// 4. Resolve the question
		resolvedQuestion, err := qtx.ResolveQuestion(ctx, repository.ResolveQuestionParams{
			ID:              questionID,
			ResolvedOutcome: pgtype.Text{String: outcome, Valid: true},
			ResolvedBy:      user.ID,
		})
		if err != nil {
			return err
		}
		result.Question = resolvedQuestion

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &result, nil
}

// CanUserResolve checks if a user can resolve a specific question
func (s *ResolutionService) CanUserResolve(user *repository.User, question *repository.Question) bool {
	if question.Status != "closed" {
		return false
	}
	isCreator := question.CreatedBy == user.ID
	isOwner := user.Role == "owner"
	return isCreator || isOwner
}
