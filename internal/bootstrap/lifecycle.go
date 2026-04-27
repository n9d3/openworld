package bootstrap

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog"
)

type Resources struct {
	Config *Config
	Logger zerolog.Logger
	DB     *sqlx.DB
}

func NewResources(ctx context.Context, serviceName string) (*Resources, error) {
	_ = ctx

	cfg, err := LoadConfig()
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}

	logger := NewLogger(serviceName, cfg.Log)

	var db *sqlx.DB

	switch cfg.Storage.Driver {
	case "sqlite":
		db, err = NewSQLite(cfg.Storage.SQLitePath)
	default:
		return nil, fmt.Errorf("unsupported storage driver: %s", cfg.Storage.Driver)
	}

	if err != nil {
		return nil, fmt.Errorf("new storage: %w", err)
	}

	if err := InitSchema(db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("init schema: %w", err)
	}

	return &Resources{
		Config: cfg,
		Logger: logger,
		DB:     db,
	}, nil
}

func (r *Resources) Close() error {
	if r.DB != nil {
		if err := r.DB.Close(); err != nil {
			return fmt.Errorf("close db: %w", err)
		}
	}

	return nil
}
