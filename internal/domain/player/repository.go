package player

import "context"

type Repository interface {
	GetByID(ctx context.Context, playerID string) (*Player, error)
	GetByAccountID(ctx context.Context, accountID string) (*Player, error)
	Create(ctx context.Context, p *Player) error
	UpdateLastLogin(ctx context.Context, playerID string) error
	UpdatePosition(ctx context.Context, playerID string, x, y, z float64) error
}
