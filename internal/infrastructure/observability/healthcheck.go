package observability

import (
	"context"

	"github.com/go-redis/redis/v8"
	"github.com/jmoiron/sqlx"
)

func CheckPostgres(ctx context.Context, db *sqlx.DB) error {
	return db.PingContext(ctx)
}

func CheckRedis(ctx context.Context, cli *redis.Client) error {
	return cli.Ping(ctx).Err()
}
