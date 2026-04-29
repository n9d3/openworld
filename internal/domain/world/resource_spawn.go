package world

import (
	"fmt"
	"math/rand"
)

func (w *World) SpawnFromConfig(configs []ResourceConfig) {
	for _, cfg := range configs {
		w.resourceConfigs[cfg.Type] = cfg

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

				RequiredTool:       cfg.RequiredTool,
				PreferredTool:      cfg.PreferredTool,
				BaseGatherDuration: cfg.BaseGatherDuration,
				ToolGatherDuration: cfg.ToolGatherDuration,
			}
		}
	}
}

func randomRange(min, max float64) float64 {
	return min + rand.Float64()*(max-min)
}
