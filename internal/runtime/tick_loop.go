package runtime

import (
	"context"
	"time"

	"github.com/rs/zerolog"

	"github.com/n9d3/openworld/internal/delivery/websocket"
	worlddomain "github.com/n9d3/openworld/internal/domain/world"
	"github.com/n9d3/openworld/internal/shared/jsonutil"
)

type TickLoop struct {
	Logger zerolog.Logger
	State  *websocket.StateStore
	Hub    *websocket.Hub
	World  *worlddomain.World

	TickRate time.Duration
	Speed    float64
}

func (t *TickLoop) Run(ctx context.Context) {
	if t.TickRate <= 0 {
		t.TickRate = 50 * time.Millisecond
	}
	if t.Speed <= 0 {
		t.Speed = 5
	}

	ticker := time.NewTicker(t.TickRate)
	defer ticker.Stop()

	last := time.Now()

	t.Logger.Info().
		Dur("tickRate", t.TickRate).
		Float64("speed", t.Speed).
		Msg("tick loop started")

	for {
		select {
		case <-ctx.Done():
			t.Logger.Info().Msg("tick loop stopped")
			return

		case now := <-ticker.C:
			dt := now.Sub(last).Seconds()
			last = now

			t.step(dt)
		}
	}
}

func (t *TickLoop) step(dt float64) {
	states := t.State.Snapshot()

	for _, cur := range states {
		if cur.InputDX == 0 && cur.InputDZ == 0 {
			continue
		}

		desiredX := cur.X + cur.InputDX*t.Speed*dt
		desiredZ := cur.Z + cur.InputDZ*t.Speed*dt

		newX, newZ := t.World.ResolveMovement(cur.X, cur.Z, desiredX, desiredZ)

		newY := t.World.GetHeight(newX, newZ)

		state := t.State.SetPosition(cur.PlayerID, newX, newY, newZ)

		out := websocket.MustMessage(websocket.Message{
			Type: websocket.MessageTypePlayerMoved,
			Data: jsonutil.MustRawMessage(websocket.PlayerMovedData{
				PlayerID: state.PlayerID,
				X:        state.X,
				Y:        state.Y,
				Z:        state.Z,
			}),
		})

		t.Hub.BroadcastAll(out)
	}
}
