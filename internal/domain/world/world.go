package world

import "sync"

type World struct {
	mu        sync.RWMutex
	resources map[string]*ResourceNode
}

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
