package auth

import "context"

type AccountRepository interface {
	GetByPlatformUserID(ctx context.Context, platform, platformUserID string) (*Account, error)
	GetByID(ctx context.Context, id string) (*Account, error)
	Create(ctx context.Context, account *Account) error
}
