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
	ErrInvalidInviteCode = errors.New("invalid invite code")
	ErrWorkspaceNotFound = errors.New("workspace not found")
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
