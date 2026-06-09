package world

import "math"

const playerCollisionRadius = 0.45

func (w *World) ResolveMovement(fromX, fromZ, toX, toZ float64) (float64, float64) {
	toX, toZ = ClampPosition(toX, toZ)
	if w.CanOccupy(toX, toZ, playerCollisionRadius) {
		return toX, toZ
	}

	if w.CanOccupy(toX, fromZ, playerCollisionRadius) {
		return toX, fromZ
	}
	if w.CanOccupy(fromX, toZ, playerCollisionRadius) {
		return fromX, toZ
	}

	return fromX, fromZ
}

func (w *World) CanOccupy(x, z, radius float64) bool {
	if !w.mapSnapshot.IsWalkableAt(x, z, radius) {
		return false
	}
	if w.mapSnapshot.CollidesWithObject(x, z, radius) {
		return false
	}
	if w.collidesWithResource(x, z, radius) {
		return false
	}
	return true
}

func (snapshot MapSnapshot) IsWalkableAt(x, z, radius float64) bool {
	samples := [][2]float64{
		{x, z},
		{x + radius, z},
		{x - radius, z},
		{x, z + radius},
		{x, z - radius},
	}

	for _, sample := range samples {
		gx := int(math.Round(sample[0] / snapshot.TileSize))
		gz := int(math.Round(sample[1] / snapshot.TileSize))
		if !snapshot.isWalkableGrid(gx, gz) {
			return false
		}
	}
	return true
}

func (snapshot MapSnapshot) isWalkableGrid(gx, gz int) bool {
	tiles := snapshot.tilesAt(gx, gz)
	if len(tiles) == 0 {
		return false
	}

	hasWalkableSurface := false
	hasRiver := false
	for _, tile := range tiles {
		switch {
		case tile.Type == MapTileGrass || isPathTile(tile.Type) || tile.Type == MapTileBridge:
			hasWalkableSurface = true
		case isRiverTile(tile.Type):
			hasRiver = true
		}
	}

	if hasWalkableSurface {
		return true
	}
	return !hasRiver
}

func (snapshot MapSnapshot) CollidesWithObject(x, z, playerRadius float64) bool {
	for _, obj := range snapshot.Objects {
		radius := mapObjectCollisionRadius(obj.Type)
		if radius <= 0 {
			continue
		}
		if distance2D(x, z, obj.X, obj.Z) < playerRadius+radius*obj.Scale {
			return true
		}
	}
	return false
}

func (w *World) collidesWithResource(x, z, playerRadius float64) bool {
	w.mu.RLock()
	defer w.mu.RUnlock()

	for _, resource := range w.resources {
		if !resource.Active {
			continue
		}
		radius := resourceCollisionRadius(resource.Type)
		if radius <= 0 {
			continue
		}
		if distance2D(x, z, resource.X, resource.Z) < playerRadius+radius {
			return true
		}
	}
	return false
}

func mapObjectCollisionRadius(objType MapObjectType) float64 {
	switch objType {
	// Kenney tree models rendered at OBJECT_BASE_SCALES ~3.0–3.4x;
	// trunk visual radius ≈ 0.3 → give a small buffer.
	case MapObjectTreePine, MapObjectTreeOak, MapObjectTreeFat:
		return 0.35
	// Large rock rendered at ~1.15x; visual radius ≈ 0.55.
	case MapObjectRockLarge:
		return 0.55
	// Small rock rendered at ~0.85x; visual radius ≈ 0.3.
	case MapObjectRockSmall:
		return 0.25
	// Mountains are kept large; they are intentional blockers.
	case MapObjectMountainHigh:
		return 2.4
	case MapObjectTent:
		return 1.4
	case MapObjectCampfire:
		return 0.45
	case MapObjectLog:
		return 0.4
	case MapObjectBush:
		return 0.3
	default:
		return 0
	}
}

func resourceCollisionRadius(resourceType ResourceType) float64 {
	switch resourceType {
	// Harvestable trees rendered at HARVESTABLE_TREE_SCALE 3.5x;
	// trunk visual radius ≈ 0.35.
	case ResourceTypeTree:
		return 0.45
	// Harvestable rocks rendered at HARVESTABLE_ROCK_SCALE 1.2x;
	// visual radius ≈ 0.5.
	case ResourceTypeRock:
		return 0.5
	default:
		return 0
	}
}

func isPathTile(tileType MapTileType) bool {
	switch tileType {
	case MapTilePath, MapTilePathBend, MapTilePathEnd, MapTilePathCross, MapTilePathSplit:
		return true
	default:
		return false
	}
}

func isRiverTile(tileType MapTileType) bool {
	switch tileType {
	case MapTileRiver, MapTileRiverBend, MapTileRiverEnd, MapTileRiverCross, MapTileRiverSplit:
		return true
	default:
		return false
	}
}

func distance2D(ax, az, bx, bz float64) float64 {
	dx := ax - bx
	dz := az - bz
	return math.Hypot(dx, dz)
}
