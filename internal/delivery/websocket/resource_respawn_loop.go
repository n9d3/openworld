package websocket

import (
	"context"
	"encoding/json"
	"time"

	"github.com/rs/zerolog"

	worlddomain "github.com/n9d3/openworld/internal/domain/world"
)

type ResourceRespawnLoop struct {
	Logger zerolog.Logger
	World  *worlddomain.World
	Hub    *Hub

	Interval time.Duration
}

func (l *ResourceRespawnLoop) Run(ctx context.Context) {
	if l.Interval <= 0 {
		l.Interval = time.Second
	}

	ticker := time.NewTicker(l.Interval)
	defer ticker.Stop()

	l.Logger.Info().Dur("interval", l.Interval).Msg("resource respawn loop started")

	for {
		select {
		case <-ctx.Done():
			l.Logger.Info().Msg("resource respawn loop stopped")
			return

		case <-ticker.C:
			l.step()
		}
	}
}

func (l *ResourceRespawnLoop) step() {
	respawned := l.World.RespawnDueResources(time.Now())
	if len(respawned) == 0 {
		return
	}

	for _, r := range respawned {
		msg, _ := json.Marshal(Message{
			Type: MessageTypeResourceSpawned,
			Data: mustJSON(r),
		})

		l.Hub.BroadcastAll(msg)
	}
}
