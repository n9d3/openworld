package world

import (
	"time"

	"github.com/n9d3/openworld/internal/domain/item"
)

type ResourceType string

const (
	ResourceTypeTree ResourceType = "tree"
	ResourceTypeRock ResourceType = "rock"
)

func (t ResourceType) ItemID() string {
	switch t {
	case ResourceTypeTree:
		return "wood"
	case ResourceTypeRock:
		return "stone"
	default:
		return string(t)
	}
}

type ResourceNode struct {
	ID           string         `json:"id"`
	Type         ResourceType   `json:"type"`
	X            float64        `json:"x"`
	Z            float64        `json:"z"`
	Active       bool           `json:"active"`
	Drops        []ResourceDrop `json:"-"`
	RespawnAfter time.Duration  `json:"-"`
	RespawnAt    *time.Time     `json:"-"`

	RequiredTool       string        `json:"-"`
	PreferredTool      string        `json:"-"`
	BaseGatherDuration time.Duration `json:"-"`
	ToolGatherDuration time.Duration `json:"-"`
}

type ResourceDrop struct {
	ItemID item.ItemID `json:"itemId"`
	Qty    int64       `json:"qty"`
}

func (w *World) initResources() {
	w.SpawnFromConfig(DefaultResourceConfigs)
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

func (w *World) RemoveResource(id string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()

	r, ok := w.resources[id]
	if !ok || !r.Active {
		return false
	}

	respawnAfter := r.RespawnAfter
	if respawnAfter <= 0 {
		respawnAfter = 10 * time.Second
	}

	respawnAt := time.Now().Add(respawnAfter)

	r.Active = false
	r.RespawnAt = &respawnAt

	println("resource removed:", r.ID, "respawnAt:", respawnAt.String())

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

		cfg, ok := w.resourceConfigs[r.Type]
		if ok {
			x, z, placed := w.randomResourcePosition(cfg)
			if placed {
				r.X = x
				r.Z = z
			}
		}

		r.Active = true
		r.RespawnAt = nil

		respawned = append(respawned, *r)
	}

	return respawned
}
