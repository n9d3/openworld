package session

import "context"

type Repository interface {
	Create(ctx context.Context, s *Session) error
	GetByRefreshToken(ctx context.Context, refreshToken string) (*Session, error)
	DeleteByRefreshToken(ctx context.Context, refreshToken string) error
	DeleteExpired(ctx context.Context) error
}
