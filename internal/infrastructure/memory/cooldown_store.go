package memory

import (
	"context"
	"sync"
	"time"

	"github.com/n9d3/openworld/internal/domain/cooldown"
)

type CooldownStore struct {
	mu   sync.Mutex
	last map[string]time.Time
}

func NewCooldownStore() *CooldownStore {
	return &CooldownStore{
		last: make(map[string]time.Time),
	}
}

func (s *CooldownStore) Allow(
	ctx context.Context,
	playerID string,
	action cooldown.Action,
	cd time.Duration,
) (bool, time.Duration, error) {
	_ = ctx

	key := string(action) + ":" + playerID

	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()

	last, ok := s.last[key]
	if !ok {
		s.last[key] = now
		return true, 0, nil
	}

	elapsed := now.Sub(last)
	if elapsed < cd {
		return false, cd - elapsed, nil
	}

	s.last[key] = now
	return true, 0, nil
}
