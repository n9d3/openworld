package world

import (
	"math"
	"sync"
)

type World struct {
	mu              sync.RWMutex
	resources       map[string]*ResourceNode
	resourceConfigs map[ResourceType]ResourceConfig
	mapSnapshot     MapSnapshot
}

const (
	WorldMinX = -50.0
	WorldMaxX = 50.0
	WorldMinZ = -50.0
	WorldMaxZ = 50.0
)

func NewWorld() *World {
	w := &World{
		resources:       make(map[string]*ResourceNode),
		resourceConfigs: make(map[ResourceType]ResourceConfig),
		mapSnapshot:     GenerateMapSnapshot(),
	}

	w.initResources()

	return w
}

func (w *World) GetHeight(x, z float64) float64 {
	ridge := math.Sin(x*0.18) * 0.9
	rolling := math.Cos(z*0.14) * 0.7
	detail := math.Sin((x+z)*0.08) * 0.35

	return ridge + rolling + detail
}

func (w *World) MapSnapshot() MapSnapshot {
	return w.mapSnapshot
}

func ClampPosition(x, z float64) (float64, float64) {
	if x < WorldMinX {
		x = WorldMinX
	}
	if x > WorldMaxX {
		x = WorldMaxX
	}
	if z < WorldMinZ {
		z = WorldMinZ
	}
	if z > WorldMaxZ {
		z = WorldMaxZ
	}
	return x, z
}

func (w *World) GetResource(id string) (ResourceNode, bool) {
	w.mu.RLock()
	defer w.mu.RUnlock()

	r, ok := w.resources[id]
	if !ok {
		return ResourceNode{}, false
	}

	cp := *r
	return cp, true
}
