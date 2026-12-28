package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/great-magician-01/front-line/internal/model"
	"github.com/great-magician-01/front-line/internal/store/sqlc"
)

const AdminUsername = "admin"

func newUUID() string {
	return uuid.NewString()
}

func (s *Store) GetUserByUsername(ctx context.Context, username string) (sqlcgen.GetUserByUsernameRow, error) {
	u, err := s.q.GetUserByUsername(ctx, username)
	if errors.Is(err, pgx.ErrNoRows) {
		return u, ErrNotFound
	}
	return u, err
}

func (s *Store) CreateSession(ctx context.Context, tokenHash []byte, userID, csrfToken string, expiresAt time.Time) error {
	return s.q.CreateSession(ctx, sqlcgen.CreateSessionParams{
		TokenHash: tokenHash,
		UserID:    userID,
		CsrfToken: csrfToken,
		ExpiresAt: expiresAt.UTC(),
	})
}

func (s *Store) GetSession(ctx context.Context, tokenHash []byte) (model.Session, error) {
	row, err := s.q.GetSessionByTokenHash(ctx, tokenHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Session{}, ErrNotFound
	}
	if err != nil {
		return model.Session{}, err
	}
	return model.Session{
		UserID:    row.UserID,
		Username:  row.Username,
		CSRFToken: row.CsrfToken,
		ExpiresAt: row.ExpiresAt,
	}, nil
}

func (s *Store) DeleteSession(ctx context.Context, tokenHash []byte) error {
	if _, err := s.q.DeleteSessionByTokenHash(ctx, tokenHash); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

func (s *Store) DeleteExpiredSessions(ctx context.Context) (int64, error) {
	n, err := s.q.DeleteExpiredSessions(ctx)
	if err != nil {
		return 0, fmt.Errorf("delete expired sessions: %w", err)
	}
	return n, nil
}
