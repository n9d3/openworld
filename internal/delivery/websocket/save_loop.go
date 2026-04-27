package websocket

import (
	"context"
	"time"

	"github.com/rs/zerolog"
)

type Saver struct {
	Logger     zerolog.Logger
	State      *StateStore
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
	s.State.mu.Lock()
	defer s.State.mu.Unlock()

	for id, p := range s.State.players {
		if !p.Dirty {
			continue
		}

		if err := s.UpdateFunc(id, p.X, p.Y, p.Z); err != nil {
			s.Logger.Error().Err(err).Str("playerID", id).Msg("save position failed")
			continue
		}

		p.Dirty = false
		s.State.players[id] = p
	}
}
