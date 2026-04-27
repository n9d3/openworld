package websocket

import (
	"context"
	"encoding/json"
	"time"

	"github.com/rs/zerolog"

	worlddomain "github.com/n9d3/openworld/internal/domain/world"
)

type TickLoop struct {
	Logger zerolog.Logger
	State  *StateStore
	Hub    *Hub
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

		newX := cur.X + cur.InputDX*t.Speed*dt
		newZ := cur.Z + cur.InputDZ*t.Speed*dt
		newY := t.World.GetHeight(newX, newZ)

		state := t.State.SetPosition(cur.PlayerID, newX, newY, newZ)

		out, _ := json.Marshal(Message{
			Type: MessageTypePlayerMoved,
			Data: mustJSON(PlayerMovedData{
				PlayerID: state.PlayerID,
				X:        state.X,
				Y:        state.Y,
				Z:        state.Z,
			}),
		})

		//t.Hub.BroadcastExcept(cur.PlayerID, out)
		t.Hub.BroadcastAll(out)
	}
}
