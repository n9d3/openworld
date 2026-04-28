package runtime

import (
	"context"
	"time"

	"github.com/rs/zerolog"

	"github.com/n9d3/openworld/internal/delivery/websocket"
	worlddomain "github.com/n9d3/openworld/internal/domain/world"
	"github.com/n9d3/openworld/internal/shared/jsonutil"
)

type ResourceRespawnLoop struct {
	Logger zerolog.Logger
	World  *worlddomain.World
	Hub    *websocket.Hub
}

func (l *ResourceRespawnLoop) Run(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			l.Logger.Info().Msg("resource respawn loop stopped")
			return

		case now := <-ticker.C:
			respawned := l.World.RespawnDueResources(now)
			if len(respawned) == 0 {
				continue
			}

			for _, r := range respawned {
				l.Hub.BroadcastAll(websocket.MustMessage(websocket.Message{
					Type: websocket.MessageTypeResourceSpawned,
					Data: jsonutil.MustRawMessage(map[string]any{
						"resource": r,
					}),
				}))
			}
		}
	}
}
