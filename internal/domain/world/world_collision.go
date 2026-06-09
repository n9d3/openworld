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
	hasTile := false
	hasRiver := false
	hasWalkableSurface := false

	for _, tile := range snapshot.Tiles {
		if tile.GridX != gx || tile.GridZ != gz {
			continue
		}

		hasTile = true
		switch {
		case tile.Type == MapTileGrass || isPathTile(tile.Type) || tile.Type == MapTileBridge:
			hasWalkableSurface = true
		case isRiverTile(tile.Type):
			hasRiver = true
		}
	}

	if !hasTile {
		return false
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
	case MapObjectTreePine, MapObjectTreeOak, MapObjectTreeFat:
		return 0.7
	case MapObjectRockLarge:
		return 0.9
	case MapObjectRockSmall:
		return 0.45
	case MapObjectMountainHigh:
		return 2.4
	case MapObjectTent:
		return 1.7
	case MapObjectCampfire:
		return 0.75
	case MapObjectLog:
		return 0.75
	case MapObjectBush:
		return 0.5
	default:
		return 0
	}
}

func resourceCollisionRadius(resourceType ResourceType) float64 {
	switch resourceType {
	case ResourceTypeTree:
		return 0.9
	case ResourceTypeRock:
		return 0.75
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
