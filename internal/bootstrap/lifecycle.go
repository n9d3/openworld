package bootstrap

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
)

type Resources struct {
	Config *Config
	Logger zerolog.Logger
	DB     *sqlx.DB
	Redis  *redis.Client
}

func NewResources(ctx context.Context, serviceName string) (*Resources, error) {
	cfg, err := LoadConfig()
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}

	logger := NewLogger(serviceName, cfg.Log)

	db, err := NewPostgres(ctx, cfg.Postgres)
	if err != nil {
		return nil, fmt.Errorf("new postgres: %w", err)
	}

	rdb, err := NewRedis(cfg.Redis)
	if err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("new redis: %w", err)
	}

	return &Resources{
		Config: cfg,
		Logger: logger,
		DB:     db,
		Redis:  rdb,
	}, nil
}

func (r *Resources) Close() error {
	var firstErr error

	if r.Redis != nil {
		if err := r.Redis.Close(); err != nil && firstErr == nil {
			firstErr = fmt.Errorf("close redis: %w", err)
		}
	}

	if r.DB != nil {
		if err := r.DB.Close(); err != nil && firstErr == nil {
			firstErr = fmt.Errorf("close db: %w", err)
		}
	}

	return firstErr
}
