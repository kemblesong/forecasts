package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/kemblesong/forecasts/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

// Service locator keys
const (
	AuthServiceKey      = "authService"
	WorkspaceServiceKey = "workspaceService"
	ConfigKey           = "config"
)

// AppConfig holds configuration for auth-related features
type AppConfig struct {
	CookieName      string
	CookieSecure    bool
	SessionDuration time.Duration
}

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrEmailExists        = errors.New("email already registered")
	ErrSessionExpired     = errors.New("session expired")
)

type AuthService struct {
	queries         *repository.Queries
	sessionDuration time.Duration
}

func NewAuthService(q *repository.Queries, sessionDuration time.Duration) *AuthService {
	return &AuthService{
		queries:         q,
		sessionDuration: sessionDuration,
	}
}

func (s *AuthService) HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

func (s *AuthService) CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

func (s *AuthService) GenerateSessionToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (*repository.Session, error) {
	user, err := s.queries.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	if !s.CheckPassword(user.PasswordHash, password) {
		return nil, ErrInvalidCredentials
	}

	token, err := s.GenerateSessionToken()
	if err != nil {
		return nil, err
	}

	session, err := s.queries.CreateSession(ctx, repository.CreateSessionParams{
		UserID:    user.ID,
		Token:     token,
		ExpiresAt: pgtype.Timestamptz{Time: time.Now().Add(s.sessionDuration), Valid: true},
	})
	if err != nil {
		return nil, err
	}

	return &session, nil
}

func (s *AuthService) ValidateSession(ctx context.Context, token string) (*repository.User, error) {
	session, err := s.queries.GetSessionByToken(ctx, token)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrSessionExpired
		}
		return nil, err
	}

	user, err := s.queries.GetUserByID(ctx, session.UserID)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (s *AuthService) Logout(ctx context.Context, token string) error {
	return s.queries.DeleteSession(ctx, token)
}

func (s *AuthService) SessionDuration() time.Duration {
	return s.sessionDuration
}

func (s *AuthService) UpdateUserName(ctx context.Context, userID pgtype.UUID, name string) (*repository.User, error) {
	user, err := s.queries.UpdateUserName(ctx, repository.UpdateUserNameParams{
		ID:   userID,
		Name: name,
	})
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *AuthService) ChangePassword(ctx context.Context, userID pgtype.UUID, currentPassword, newPassword string) error {
	user, err := s.queries.GetUserByID(ctx, userID)
	if err != nil {
		return err
	}

	if !s.CheckPassword(user.PasswordHash, currentPassword) {
		return ErrInvalidCredentials
	}

	newHash, err := s.HashPassword(newPassword)
	if err != nil {
		return err
	}

	_, err = s.queries.UpdateUserPassword(ctx, repository.UpdateUserPasswordParams{
		ID:           userID,
		PasswordHash: newHash,
	})
	return err
}
