package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jmoiron/sqlx"

	playerdomain "github.com/n9d3/openworld/internal/domain/player"
)

type PlayerRepo struct {
	DB *sqlx.DB
}

func (r *PlayerRepo) GetByID(ctx context.Context, playerID string) (*playerdomain.Player, error) {
	const query = `
		SELECT
			id, account_id, name, level,
			hp, hp_max, stamina, stamina_max,
			hunger, thirst, map_id,
			pos_x, pos_y, pos_z,
			last_login_at, created_at, updated_at
		FROM players
		WHERE id = $1
	`

	var p playerdomain.Player
	if err := r.DB.GetContext(ctx, &p, query, playerID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, playerdomain.ErrPlayerNotFound
		}
		return nil, err
	}

	return &p, nil
}

func (r *PlayerRepo) GetByAccountID(ctx context.Context, accountID string) (*playerdomain.Player, error) {
	const query = `
		SELECT
			id, account_id, name, level,
			hp, hp_max, stamina, stamina_max,
			hunger, thirst, map_id,
			pos_x, pos_y, pos_z,
			last_login_at, created_at, updated_at
		FROM players
		WHERE account_id = $1
	`

	var p playerdomain.Player
	if err := r.DB.GetContext(ctx, &p, query, accountID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, playerdomain.ErrPlayerNotFound
		}
		return nil, err
	}

	return &p, nil
}

func (r *PlayerRepo) Create(ctx context.Context, p *playerdomain.Player) error {
	const query = `
		INSERT INTO players (
			id, account_id, name, level,
			hp, hp_max, stamina, stamina_max,
			hunger, thirst, map_id,
			pos_x, pos_y, pos_z,
			last_login_at, created_at, updated_at
		) VALUES (
			:id, :account_id, :name, :level,
			:hp, :hp_max, :stamina, :stamina_max,
			:hunger, :thirst, :map_id,
			:pos_x, :pos_y, :pos_z,
			:last_login_at, :created_at, :updated_at
		)
	`

	_, err := r.DB.NamedExecContext(ctx, query, p)
	return err
}

func (r *PlayerRepo) UpdateLastLogin(ctx context.Context, playerID string) error {
	const query = `
		UPDATE players
		SET last_login_at = NOW(), updated_at = NOW()
		WHERE id = $1
	`

	_, err := r.DB.ExecContext(ctx, query, playerID)
	return err
}
