package world

import (
	"fmt"
	"math"
	"math/rand"
)

func (w *World) SpawnFromConfig(configs []ResourceConfig) {
	for _, cfg := range configs {
		w.resourceConfigs[cfg.Type] = cfg

		for i := 0; i < cfg.Count; i++ {
			id := fmt.Sprintf("%s_%d", cfg.Type, i+1)
			x, z, ok := w.randomResourcePosition(cfg)
			if !ok {
				continue
			}

			w.resources[id] = &ResourceNode{
				ID:           id,
				Type:         cfg.Type,
				X:            x,
				Z:            z,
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

func (w *World) randomResourcePosition(cfg ResourceConfig) (float64, float64, bool) {
	candidates := w.resourceCandidateCells(cfg)
	if len(candidates) == 0 {
		return 0, 0, false
	}

	for attempt := 0; attempt < 128; attempt++ {
		cell := candidates[rand.Intn(len(candidates))]
		x, z := gridToWorld(cell[0], cell[1])
		jx := (rand.Float64()*2 - 1) * w.mapSnapshot.TileSize * 0.28
		jz := (rand.Float64()*2 - 1) * w.mapSnapshot.TileSize * 0.28
		x += jx
		z += jz

		if x < cfg.MinX || x > cfg.MaxX || z < cfg.MinZ || z > cfg.MaxZ {
			continue
		}
		if !w.mapSnapshot.CanPlaceResourceAt(x, z) {
			continue
		}
		return x, z, true
	}

	return 0, 0, false
}

func (w *World) resourceCandidateCells(cfg ResourceConfig) [][2]int {
	blocked := w.mapSnapshot.resourceBlockedCells()
	candidates := make([][2]int, 0, 64)

	minGX := int(math.Floor(cfg.MinX / w.mapSnapshot.TileSize))
	maxGX := int(math.Ceil(cfg.MaxX / w.mapSnapshot.TileSize))
	minGZ := int(math.Floor(cfg.MinZ / w.mapSnapshot.TileSize))
	maxGZ := int(math.Ceil(cfg.MaxZ / w.mapSnapshot.TileSize))

	for gz := minGZ; gz <= maxGZ; gz++ {
		for gx := minGX; gx <= maxGX; gx++ {
			if blocked[[2]int{gx, gz}] {
				continue
			}
			candidates = append(candidates, [2]int{gx, gz})
		}
	}

	if cfg.Type == ResourceTypeRock {
		return w.prioritizeRiverAdjacentCells(candidates, blocked)
	}

	return candidates
}

func (w *World) prioritizeRiverAdjacentCells(candidates [][2]int, blocked map[[2]int]bool) [][2]int {
	riverAdjacent := make([][2]int, 0, len(candidates))
	for _, cell := range candidates {
		if isAdjacentToBlocked(cell, blocked) {
			riverAdjacent = append(riverAdjacent, cell)
		}
	}
	if len(riverAdjacent) > 0 {
		return riverAdjacent
	}
	return candidates
}

func isAdjacentToBlocked(cell [2]int, blocked map[[2]int]bool) bool {
	for _, delta := range [][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}} {
		if blocked[[2]int{cell[0] + delta[0], cell[1] + delta[1]}] {
			return true
		}
	}
	return false
}

func randomRange(min, max float64) float64 {
	return min + rand.Float64()*(max-min)
}
