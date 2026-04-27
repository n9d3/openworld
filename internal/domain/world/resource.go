package world

import "time"

type ResourceNode struct {
	ID        string     `json:"id"`
	Type      string     `json:"type"`
	X         float64    `json:"x"`
	Z         float64    `json:"z"`
	Active    bool       `json:"active"`
	RespawnAt *time.Time `json:"-"`
}

func (w *World) initResources() {
	w.resources["tree_1"] = &ResourceNode{
		ID:     "tree_1",
		Type:   "wood",
		X:      3,
		Z:      2,
		Active: true,
	}
}

func (w *World) ListResources() []ResourceNode {
	w.mu.RLock()
	defer w.mu.RUnlock()

	result := make([]ResourceNode, 0, len(w.resources))
	for _, r := range w.resources {
		if r.Active {
			result = append(result, *r)
		}
	}

	return result
}

func (w *World) RemoveResource(id string, respawnAfter time.Duration) bool {
	w.mu.Lock()
	defer w.mu.Unlock()

	r, ok := w.resources[id]
	if !ok || !r.Active {
		return false
	}

	respawnAt := time.Now().Add(respawnAfter)

	r.Active = false
	r.RespawnAt = &respawnAt

	return true
}

func (w *World) RespawnDueResources(now time.Time) []ResourceNode {
	w.mu.Lock()
	defer w.mu.Unlock()

	var respawned []ResourceNode

	for _, r := range w.resources {
		if r.Active || r.RespawnAt == nil {
			continue
		}

		if now.Before(*r.RespawnAt) {
			continue
		}

		r.Active = true
		r.RespawnAt = nil

		respawned = append(respawned, *r)
	}

	return respawned
}
