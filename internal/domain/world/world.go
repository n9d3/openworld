package world

import "sync"

type World struct {
	mu        sync.RWMutex
	resources map[string]*ResourceNode
}

const (
	WorldMinX = -50.0
	WorldMaxX = 50.0
	WorldMinZ = -50.0
	WorldMaxZ = 50.0
)

func NewWorld() *World {
	w := &World{
		resources: make(map[string]*ResourceNode),
	}

	w.initResources()

	return w
}

func (w *World) GetHeight(x, z float64) float64 {
	return 0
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
