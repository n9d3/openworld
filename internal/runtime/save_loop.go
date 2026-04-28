package runtime

import (
	"context"
	"time"

	"github.com/rs/zerolog"

	"github.com/n9d3/openworld/internal/delivery/websocket"
)

type Saver struct {
	Logger     zerolog.Logger
	State      *websocket.StateStore
	UpdateFunc func(playerID string, x, y, z float64) error
}

func (s *Saver) Run(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			s.Logger.Info().Msg("save loop stopped")
			return

		case <-ticker.C:
			s.flush()
		}
	}
}

func (s *Saver) flush() {
	players := s.State.DirtyPlayers()

	for _, p := range players {
		if err := s.UpdateFunc(p.PlayerID, p.X, p.Y, p.Z); err != nil {
			s.Logger.Error().
				Err(err).
				Str("playerID", p.PlayerID).
				Msg("save position failed")
			continue
		}

		s.State.MarkClean(p.PlayerID)
	}
}
