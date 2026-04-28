package websocket

import "sync"

type PlayerState struct {
	PlayerID string  `json:"playerId"`
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
	Z        float64 `json:"z"`

	InputDX float64 `json:"-"`
	InputDZ float64 `json:"-"`

	Dirty bool `json:"-"`
}

type StateStore struct {
	mu      sync.RWMutex
	players map[string]PlayerState
}

func NewStateStore() *StateStore {
	return &StateStore{
		players: make(map[string]PlayerState),
	}
}

// 初始（從 DB 載入）
func (s *StateStore) SetInitialPosition(playerID string, x, y, z float64) PlayerState {
	s.mu.Lock()
	defer s.mu.Unlock()

	state := PlayerState{
		PlayerID: playerID,
		X:        x,
		Y:        y,
		Z:        z,
		Dirty:    false,
	}

	s.players[playerID] = state
	return state
}

// 移動（client 操作）
func (s *StateStore) SetPosition(playerID string, x, y, z float64) PlayerState {
	s.mu.Lock()
	defer s.mu.Unlock()

	state := PlayerState{
		PlayerID: playerID,
		X:        x,
		Y:        y,
		Z:        z,
		Dirty:    true,
	}

	s.players[playerID] = state
	return state
}

func (s *StateStore) GetPosition(playerID string) (PlayerState, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	state, ok := s.players[playerID]
	return state, ok
}

func (s *StateStore) ListPlayersExcept(playerID string) []PlayerState {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]PlayerState, 0, len(s.players))

	for id, state := range s.players {
		if id == playerID {
			continue
		}
		result = append(result, state)
	}

	return result
}

func (s *StateStore) Remove(playerID string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.players, playerID)
}

func (s *StateStore) SetInput(playerID string, dx, dz float64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	state, ok := s.players[playerID]
	if !ok {
		return
	}

	state.InputDX = dx
	state.InputDZ = dz
	s.players[playerID] = state
}

func (s *StateStore) Snapshot() []PlayerState {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]PlayerState, 0, len(s.players))
	for _, state := range s.players {
		result = append(result, state)
	}

	return result
}

func (s *StateStore) DirtyPlayers() []PlayerState {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]PlayerState, 0)

	for _, p := range s.players {
		if p.Dirty {
			result = append(result, p)
		}
	}

	return result
}

func (s *StateStore) MarkClean(playerID string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	p, ok := s.players[playerID]
	if !ok {
		return
	}

	p.Dirty = false
	s.players[playerID] = p
}
