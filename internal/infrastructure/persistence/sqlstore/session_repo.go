package sqlstore

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jmoiron/sqlx"

	sessiondomain "github.com/n9d3/openworld/internal/domain/session"
)

type SessionRepo struct {
	DB *sqlx.DB
}

func (r *SessionRepo) Create(ctx context.Context, s *sessiondomain.Session) error {
	const query = `
		INSERT INTO player_sessions (
			id, account_id, player_id, refresh_token, expired_at, created_at, updated_at
		) VALUES (
			:id, :account_id, :player_id, :refresh_token, :expired_at, :created_at, :updated_at
		)
	`

	_, err := r.DB.NamedExecContext(ctx, query, s)
	return err
}

func (r *SessionRepo) GetByRefreshToken(ctx context.Context, refreshToken string) (*sessiondomain.Session, error) {
	const query = `
		SELECT id, account_id, player_id, refresh_token, expired_at, created_at, updated_at
		FROM player_sessions
		WHERE refresh_token = $1
	`

	var s sessiondomain.Session
	if err := r.DB.GetContext(ctx, &s, query, refreshToken); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, sessiondomain.ErrSessionNotFound
		}
		return nil, err
	}

	return &s, nil
}

func (r *SessionRepo) DeleteByRefreshToken(ctx context.Context, refreshToken string) error {
	const query = `DELETE FROM player_sessions WHERE refresh_token = $1`
	_, err := r.DB.ExecContext(ctx, query, refreshToken)
	return err
}

func (r *SessionRepo) DeleteExpired(ctx context.Context) error {
	const query = `DELETE FROM player_sessions WHERE expired_at < NOW()`
	_, err := r.DB.ExecContext(ctx, query)
	return err
}
