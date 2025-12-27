package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kemblesong/forecasts/internal/repository"
)

var (
	ErrInvalidInviteCode  = errors.New("invalid invite code")
	ErrWorkspaceNotFound  = errors.New("workspace not found")
	ErrNotWorkspaceOwner  = errors.New("user is not the workspace owner")
	ErrCannotRemoveSelf   = errors.New("cannot remove yourself from workspace")
	ErrUserNotInWorkspace = errors.New("user not in this workspace")
)

type WorkspaceService struct {
	pool        *pgxpool.Pool
	queries     *repository.Queries
	authService *AuthService
}

func NewWorkspaceService(pool *pgxpool.Pool, q *repository.Queries, auth *AuthService) *WorkspaceService {
	return &WorkspaceService{
		pool:        pool,
		queries:     q,
		authService: auth,
	}
}

func (s *WorkspaceService) generateInviteCode() string {
	bytes := make([]byte, 4)
	rand.Read(bytes)
	return strings.ToUpper(hex.EncodeToString(bytes))
}

var nonAlphanumeric = regexp.MustCompile(`[^a-z0-9]+`)

func (s *WorkspaceService) generateSlug(name string) string {
	slug := strings.ToLower(name)
	slug = nonAlphanumeric.ReplaceAllString(slug, "-")
	slug = strings.Trim(slug, "-")
	bytes := make([]byte, 3)
	rand.Read(bytes)
	return slug + "-" + hex.EncodeToString(bytes)
}

// CreateWithOwner creates a new workspace and user in a transaction
func (s *WorkspaceService) CreateWithOwner(ctx context.Context, workspaceName, email, password, name string) (*repository.Workspace, *repository.User, *repository.Session, error) {
	var workspace repository.Workspace
	var user repository.User
	var session repository.Session

	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		qtx := s.queries.WithTx(tx)

		// 1. Create workspace (without owner initially)
		ws, err := qtx.CreateWorkspace(ctx, repository.CreateWorkspaceParams{
			Name:       workspaceName,
			Slug:       s.generateSlug(workspaceName),
			OwnerID:    pgtype.UUID{Valid: false},
			InviteCode: s.generateInviteCode(),
		})
		if err != nil {
			return err
		}
		workspace = ws

		// 2. Hash password
		hash, err := s.authService.HashPassword(password)
		if err != nil {
			return err
		}

		// 3. Create user as owner
		u, err := qtx.CreateUser(ctx, repository.CreateUserParams{
			Email:        email,
			Name:         name,
			WorkspaceID:  ws.ID,
			Role:         "owner",
			PasswordHash: hash,
		})
		if err != nil {
			return err
		}
		user = u

		// 4. Update workspace with owner
		err = qtx.UpdateWorkspaceOwner(ctx, repository.UpdateWorkspaceOwnerParams{
			ID:      ws.ID,
			OwnerID: u.ID,
		})
		if err != nil {
			return err
		}

		// 5. Create session
		token, err := s.authService.GenerateSessionToken()
		if err != nil {
			return err
		}
		sess, err := qtx.CreateSession(ctx, repository.CreateSessionParams{
			UserID:    u.ID,
			Token:     token,
			ExpiresAt: pgtype.Timestamptz{Time: time.Now().Add(s.authService.SessionDuration()), Valid: true},
		})
		if err != nil {
			return err
		}
		session = sess

		return nil
	})

	if err != nil {
		return nil, nil, nil, err
	}

	return &workspace, &user, &session, nil
}

// JoinByInviteCode joins an existing workspace via invite code
func (s *WorkspaceService) JoinByInviteCode(ctx context.Context, inviteCode, email, password, name string) (*repository.Workspace, *repository.User, *repository.Session, error) {
	var workspace repository.Workspace
	var user repository.User
	var session repository.Session

	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		qtx := s.queries.WithTx(tx)

		// 1. Find workspace by invite code
		ws, err := qtx.GetWorkspaceByInviteCode(ctx, inviteCode)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrInvalidInviteCode
			}
			return err
		}
		workspace = ws

		// 2. Hash password
		hash, err := s.authService.HashPassword(password)
		if err != nil {
			return err
		}

		// 3. Create user as member
		u, err := qtx.CreateUser(ctx, repository.CreateUserParams{
			Email:        email,
			Name:         name,
			WorkspaceID:  ws.ID,
			Role:         "member",
			PasswordHash: hash,
		})
		if err != nil {
			return err
		}
		user = u

		// 4. Create session
		token, err := s.authService.GenerateSessionToken()
		if err != nil {
			return err
		}
		sess, err := qtx.CreateSession(ctx, repository.CreateSessionParams{
			UserID:    u.ID,
			Token:     token,
			ExpiresAt: pgtype.Timestamptz{Time: time.Now().Add(s.authService.SessionDuration()), Valid: true},
		})
		if err != nil {
			return err
		}
		session = sess

		return nil
	})

	if err != nil {
		return nil, nil, nil, err
	}

	return &workspace, &user, &session, nil
}

func (s *WorkspaceService) GetWorkspaceByID(ctx context.Context, workspaceID pgtype.UUID) (*repository.Workspace, error) {
	ws, err := s.queries.GetWorkspaceByID(ctx, workspaceID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrWorkspaceNotFound
		}
		return nil, err
	}
	return &ws, nil
}

func (s *WorkspaceService) UpdateWorkspaceName(ctx context.Context, workspaceID, userID pgtype.UUID, newName string) (*repository.Workspace, error) {
	ws, err := s.queries.GetWorkspaceByID(ctx, workspaceID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrWorkspaceNotFound
		}
		return nil, err
	}

	if ws.OwnerID != userID {
		return nil, ErrNotWorkspaceOwner
	}

	updated, err := s.queries.UpdateWorkspaceName(ctx, repository.UpdateWorkspaceNameParams{
		ID:   workspaceID,
		Name: newName,
	})
	if err != nil {
		return nil, err
	}

	return &updated, nil
}

func (s *WorkspaceService) RegenerateInviteCode(ctx context.Context, workspaceID, userID pgtype.UUID) (*repository.Workspace, error) {
	ws, err := s.queries.GetWorkspaceByID(ctx, workspaceID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrWorkspaceNotFound
		}
		return nil, err
	}

	if ws.OwnerID != userID {
		return nil, ErrNotWorkspaceOwner
	}

	newCode := s.generateInviteCode()
	updated, err := s.queries.UpdateWorkspaceInviteCode(ctx, repository.UpdateWorkspaceInviteCodeParams{
		ID:         workspaceID,
		InviteCode: newCode,
	})
	if err != nil {
		return nil, err
	}

	return &updated, nil
}

func (s *WorkspaceService) GetWorkspaceUsers(ctx context.Context, workspaceID pgtype.UUID) ([]repository.User, error) {
	return s.queries.GetUsersByWorkspace(ctx, workspaceID)
}

func (s *WorkspaceService) RemoveUser(ctx context.Context, workspaceID, ownerID, targetUserID pgtype.UUID) error {
	// Verify workspace exists and caller is owner
	ws, err := s.queries.GetWorkspaceByID(ctx, workspaceID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrWorkspaceNotFound
		}
		return err
	}

	if ws.OwnerID != ownerID {
		return ErrNotWorkspaceOwner
	}

	// Owner cannot remove themselves
	if ownerID == targetUserID {
		return ErrCannotRemoveSelf
	}

	// Verify target user is in this workspace
	targetUser, err := s.queries.GetUserByID(ctx, targetUserID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrUserNotInWorkspace
		}
		return err
	}
	if targetUser.WorkspaceID != workspaceID {
		return ErrUserNotInWorkspace
	}

	// Use transaction to reassign questions and delete user
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		qtx := s.queries.WithTx(tx)

		// Reassign questions created by this user to the owner
		err := qtx.ReassignQuestions(ctx, repository.ReassignQuestionsParams{
			CreatedBy:   targetUserID,
			CreatedBy_2: ownerID,
		})
		if err != nil {
			return err
		}

		// Delete the user (positions and trades will cascade)
		return qtx.DeleteUser(ctx, targetUserID)
	})
}
