package world

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/n9d3/openworld/internal/domain/item"
)

type ResourceSpawnConfig struct {
	Type         ResourceType
	Count        int
	RespawnAfter time.Duration
	MinX         float64
	MaxX         float64
	MinZ         float64
	MaxZ         float64
}

func (w *World) SpawnFromConfig(configs []ResourceConfig) {
	for _, cfg := range configs {
		for i := 0; i < cfg.Count; i++ {
			id := fmt.Sprintf("%s_%d", cfg.Type, i+1)

			w.resources[id] = &ResourceNode{
				ID:           id,
				Type:         cfg.Type,
				X:            randomRange(cfg.MinX, cfg.MaxX),
				Z:            randomRange(cfg.MinZ, cfg.MaxZ),
				Active:       true,
				RespawnAfter: cfg.RespawnAfter,
				Drops:        cfg.Drops,
				MinX:         cfg.MinX,
				MaxX:         cfg.MaxX,
				MinZ:         cfg.MinZ,
				MaxZ:         cfg.MaxZ,
			}
		}
	}
}

func (w *World) SpawnResources(configs []ResourceSpawnConfig) {
	for _, cfg := range configs {
		for i := 0; i < cfg.Count; i++ {
			id := fmt.Sprintf("%s_%d", cfg.Type, i+1)

			node := &ResourceNode{
				ID:           id,
				Type:         cfg.Type,
				X:            randomRange(cfg.MinX, cfg.MaxX),
				Z:            randomRange(cfg.MinZ, cfg.MaxZ),
				Active:       true,
				RespawnAfter: cfg.RespawnAfter,
				Drops:        defaultDrops(cfg.Type),
			}

			w.resources[id] = node
		}
	}
}

func defaultDrops(t ResourceType) []ResourceDrop {
	switch t {
	case ResourceTypeTree:
		return []ResourceDrop{
			{ItemID: item.ItemWood, Qty: 3},
		}
	case ResourceTypeRock:
		return []ResourceDrop{
			{ItemID: item.ItemStone, Qty: 2},
		}
	default:
		return nil
	}
}

func randomRange(min, max float64) float64 {
	return min + rand.Float64()*(max-min)
}
