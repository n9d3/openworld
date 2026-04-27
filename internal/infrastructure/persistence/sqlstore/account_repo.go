package sqlstore

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jmoiron/sqlx"

	authdomain "github.com/n9d3/openworld/internal/domain/auth"
)

type AccountRepo struct {
	DB *sqlx.DB
}

func (r *AccountRepo) GetByPlatformUserID(ctx context.Context, platform, platformUserID string) (*authdomain.Account, error) {
	const query = `
		SELECT id, platform, platform_user_id, created_at, updated_at
		FROM accounts
		WHERE platform = $1 AND platform_user_id = $2
	`

	var acc authdomain.Account
	if err := r.DB.GetContext(ctx, &acc, query, platform, platformUserID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, authdomain.ErrAccountNotFound
		}
		return nil, err
	}

	return &acc, nil
}

func (r *AccountRepo) GetByID(ctx context.Context, id string) (*authdomain.Account, error) {
	const query = `
		SELECT id, platform, platform_user_id, created_at, updated_at
		FROM accounts
		WHERE id = $1
	`

	var acc authdomain.Account
	if err := r.DB.GetContext(ctx, &acc, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, authdomain.ErrAccountNotFound
		}
		return nil, err
	}

	return &acc, nil
}

func (r *AccountRepo) Create(ctx context.Context, account *authdomain.Account) error {
	const query = `
		INSERT INTO accounts (
			id, platform, platform_user_id, created_at, updated_at
		) VALUES (
			:id, :platform, :platform_user_id, :created_at, :updated_at
		)
	`

	_, err := r.DB.NamedExecContext(ctx, query, account)
	return err
}
