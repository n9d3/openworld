package websocket

import "sync"

type PlayerState struct {
	PlayerID string `json:"playerId"`
	Name     string `json:"name"`

	X float64 `json:"x"`
	Y float64 `json:"y"`
	Z float64 `json:"z"`

	HP    int `json:"hp"`
	MaxHP int `json:"maxHp"`

	InputDX float64 `json:"-"`
	InputDZ float64 `json:"-"`

	Equipped map[string]string // slot -> itemId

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
func (s *StateStore) SetInitialPlayer(playerID, name string, x, y, z float64) PlayerState {
	s.mu.Lock()
	defer s.mu.Unlock()

	p := PlayerState{
		PlayerID: playerID,
		Name:     name,
		X:        x,
		Y:        y,
		Z:        z,
		HP:       100,
		MaxHP:    100,
		Equipped: map[string]string{},
		Dirty:    false,
	}

	s.players[playerID] = p
	return p
}

// 移動（client 操作）
func (s *StateStore) SetPosition(playerID string, x, y, z float64) PlayerState {
	s.mu.Lock()
	defer s.mu.Unlock()

	p := s.players[playerID]
	p.X = x
	p.Y = y
	p.Z = z
	p.Dirty = true

	s.players[playerID] = p
	return p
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

func (s *StateStore) SetEquip(playerID, slot, itemID string) PlayerState {
	s.mu.Lock()
	defer s.mu.Unlock()

	p := s.players[playerID]

	if p.Equipped == nil {
		p.Equipped = make(map[string]string)
	}

	p.Equipped[slot] = itemID

	s.players[playerID] = p
	return p
}

func (s *StateStore) GetEquipped(playerID, slot string) string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	p, ok := s.players[playerID]
	if !ok || p.Equipped == nil {
		return ""
	}

	return p.Equipped[slot]
}
