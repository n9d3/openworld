package cooldown

import (
	"context"
	"time"
)

type Action string

const (
	ActionGather Action = "gather"
)

type Store interface {
	Allow(ctx context.Context, playerID string, action Action, cooldown time.Duration) (bool, time.Duration, error)
}
