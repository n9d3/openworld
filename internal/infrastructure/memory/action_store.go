package memory

import (
	"sync"

	actiondomain "github.com/n9d3/openworld/internal/domain/action"
)

type ActionStore struct {
	mu      sync.Mutex
	actions map[string]actiondomain.Action
}

func NewActionStore() *ActionStore {
	return &ActionStore{
		actions: make(map[string]actiondomain.Action),
	}
}

func (s *ActionStore) Start(a actiondomain.Action) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.actions[a.PlayerID]; ok {
		return false
	}

	s.actions[a.PlayerID] = a
	return true
}

func (s *ActionStore) Get(playerID string) (actiondomain.Action, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	a, ok := s.actions[playerID]
	return a, ok
}

func (s *ActionStore) Clear(playerID string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.actions, playerID)
}

func (s *ActionStore) List() []actiondomain.Action {
	s.mu.Lock()
	defer s.mu.Unlock()

	result := make([]actiondomain.Action, 0, len(s.actions))
	for _, a := range s.actions {
		result = append(result, a)
	}

	return result
}
