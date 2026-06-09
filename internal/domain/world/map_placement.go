package world

import "math"

type terrainKind int

const (
	terrainGrass terrainKind = iota
	terrainRiver
	terrainPath
	terrainBridge
)

type terrainGrid struct {
	tileSize    float64
	radius      int
	kinds       map[[2]int]terrainKind
	bridgeCoord [2]int
}

func newTerrainGrid(tileSize float64, radius int) terrainGrid {
	return terrainGrid{
		tileSize: tileSize,
		radius:   radius,
		kinds:    make(map[[2]int]terrainKind),
	}
}

func (g terrainGrid) inBounds(gx, gz int) bool {
	return gx >= -g.radius && gx <= g.radius && gz >= -g.radius && gz <= g.radius
}

func (g terrainGrid) setKind(gx, gz int, kind terrainKind) {
	if !g.inBounds(gx, gz) {
		return
	}
	g.kinds[[2]int{gx, gz}] = kind
}

func (g terrainGrid) kindAt(gx, gz int) terrainKind {
	if !g.inBounds(gx, gz) {
		return terrainGrass
	}
	kind, ok := g.kinds[[2]int{gx, gz}]
	if !ok {
		return terrainGrass
	}
	return kind
}

func (g terrainGrid) worldToGrid(x, z float64) (int, int) {
	return int(math.Round(x / g.tileSize)), int(math.Round(z / g.tileSize))
}

func (g terrainGrid) isBlockedKind(kind terrainKind, bufferTiles int) bool {
	switch kind {
	case terrainRiver, terrainPath, terrainBridge:
		return true
	default:
		return bufferTiles > 0 && kind != terrainGrass
	}
}

func (g terrainGrid) isBlockedGrid(gx, gz, bufferTiles int) bool {
	for dx := -bufferTiles; dx <= bufferTiles; dx++ {
		for dz := -bufferTiles; dz <= bufferTiles; dz++ {
			kind := g.kindAt(gx+dx, gz+dz)
			if kind == terrainRiver || kind == terrainPath || kind == terrainBridge {
				return true
			}
		}
	}
	return false
}

func (g terrainGrid) CanPlaceObjectAt(x, z float64, bufferTiles int) bool {
	gx, gz := g.worldToGrid(x, z)
	return !g.isBlockedGrid(gx, gz, bufferTiles)
}

func (g terrainGrid) CanPlaceResourceAt(x, z float64) bool {
	gx, gz := g.worldToGrid(x, z)
	return g.kindAt(gx, gz) == terrainGrass && !g.isBlockedGrid(gx, gz, 1)
}

func (g terrainGrid) grassCells(bufferTiles int) [][2]int {
	cells := make([][2]int, 0, (g.radius*2+1)*(g.radius*2+1))
	for gz := -g.radius; gz <= g.radius; gz++ {
		for gx := -g.radius; gx <= g.radius; gx++ {
			if g.kindAt(gx, gz) == terrainGrass && !g.isBlockedGrid(gx, gz, bufferTiles) {
				cells = append(cells, [2]int{gx, gz})
			}
		}
	}
	return cells
}

func (g terrainGrid) riverAdjacentGrassCells() [][2]int {
	cells := make([][2]int, 0, 32)
	seen := make(map[[2]int]bool)
	for coord, kind := range g.kinds {
		if kind != terrainRiver && kind != terrainBridge {
			continue
		}
		for _, delta := range [][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}} {
			neighbor := [2]int{coord[0] + delta[0], coord[1] + delta[1]}
			if seen[neighbor] {
				continue
			}
			if g.kindAt(neighbor[0], neighbor[1]) != terrainGrass {
				continue
			}
			if g.isBlockedGrid(neighbor[0], neighbor[1], 1) {
				continue
			}
			seen[neighbor] = true
			cells = append(cells, neighbor)
		}
	}
	return cells
}
