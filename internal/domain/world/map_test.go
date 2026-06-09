package world

import (
	"strings"
	"testing"
)

func TestGenerateMapSnapshotProducesFullGrid(t *testing.T) {
	snapshot := GenerateMapSnapshot()

	if snapshot.TileSize != mapTileSize {
		t.Fatalf("tile size = %v, want %v", snapshot.TileSize, mapTileSize)
	}

	expectedTiles := (mapGridRadius*2 + 1) * (mapGridRadius*2 + 1)
	if len(snapshot.Tiles) < expectedTiles {
		t.Fatalf("tiles = %d, want at least %d", len(snapshot.Tiles), expectedTiles)
	}

	grassCount := 0
	riverCount := 0
	bridgeCount := 0
	for _, tile := range snapshot.Tiles {
		switch {
		case tile.Type == MapTileGrass:
			grassCount++
		case strings.HasPrefix(string(tile.Type), "ground_river"):
			riverCount++
		case tile.Type == MapTileBridge:
			bridgeCount++
		}
	}

	if grassCount == 0 {
		t.Fatal("expected grass tiles")
	}
	if riverCount == 0 {
		t.Fatal("expected river tiles")
	}
	if bridgeCount == 0 {
		t.Fatal("expected bridge tile")
	}
}

func TestGeneratedObjectsAvoidWaterRoadBridge(t *testing.T) {
	snapshot := GenerateMapSnapshot()

	for _, obj := range snapshot.Objects {
		if strings.HasPrefix(obj.ID, "mountain_") {
			continue
		}
		if snapshot.BlocksResourceAt(obj.X, obj.Z) {
			t.Fatalf("object %s at (%.2f, %.2f) is on blocked terrain", obj.ID, obj.X, obj.Z)
		}
	}
}

func TestBlocksResourceAtRejectsRiverAndBuffer(t *testing.T) {
	snapshot := GenerateMapSnapshot()

	blocked := false
	for _, tile := range snapshot.Tiles {
		if strings.HasPrefix(string(tile.Type), "ground_river") {
			if !snapshot.BlocksResourceAt(tile.X, tile.Z) {
				t.Fatalf("river tile (%d,%d) should block resources", tile.GridX, tile.GridZ)
			}
			blocked = true
		}
	}
	if !blocked {
		t.Fatal("expected at least one river tile")
	}
}

func TestSpawnFromConfigAvoidsWater(t *testing.T) {
	w := NewWorld()

	for _, resource := range w.ListResources() {
		if w.mapSnapshot.BlocksResourceAt(resource.X, resource.Z) {
			t.Fatalf("resource %s spawned on blocked terrain at (%.2f, %.2f)", resource.ID, resource.X, resource.Z)
		}
	}
}

func TestRiverTileConnectionsClassified(t *testing.T) {
	snapshot := GenerateMapSnapshot()

	for _, tile := range snapshot.Tiles {
		if tile.Type != MapTileRiverSplit && tile.Type != MapTileRiverCross && tile.Type != MapTileRiverBend {
			continue
		}
		if tile.Connections == "" {
			t.Fatalf("tile %s missing connections", tile.ID)
		}
	}
}

func TestBridgeCrossingHasWalkablePathLayer(t *testing.T) {
	snapshot := GenerateMapSnapshot()
	bridgeCoord := [2]int{-2, -1}

	hasRiver := false
	hasPath := false
	hasBridge := false
	for _, tile := range snapshot.Tiles {
		if tile.GridX != bridgeCoord[0] || tile.GridZ != bridgeCoord[1] {
			continue
		}

		if strings.HasPrefix(string(tile.Type), "ground_river") {
			hasRiver = true
			if tile.Connections != "NS" {
				t.Fatalf("bridge river connections = %q, want NS", tile.Connections)
			}
		}
		if strings.HasPrefix(string(tile.Type), "ground_path") {
			hasPath = true
			if tile.Connections != "EW" {
				t.Fatalf("bridge path connections = %q, want EW", tile.Connections)
			}
		}
		if tile.Type == MapTileBridge {
			hasBridge = true
		}
	}

	if !hasRiver || !hasPath || !hasBridge {
		t.Fatalf("bridge crossing layers river=%v path=%v bridge=%v, want all true", hasRiver, hasPath, hasBridge)
	}
}

func TestWalkableCollisionRules(t *testing.T) {
	snapshot := GenerateMapSnapshot()

	for _, tile := range snapshot.Tiles {
		if tile.Type == MapTileRiver {
			if snapshot.IsWalkableAt(tile.X, tile.Z, playerCollisionRadius) {
				t.Fatalf("river tile (%d,%d) should not be walkable", tile.GridX, tile.GridZ)
			}
			break
		}
	}

	bridgeX, bridgeZ := gridToWorld(-2, -1)
	if !snapshot.IsWalkableAt(bridgeX, bridgeZ, playerCollisionRadius) {
		t.Fatal("bridge crossing should be walkable")
	}
}

func TestResolveMovementBlocksObjectsAndResources(t *testing.T) {
	w := NewWorld()

	for _, obj := range w.mapSnapshot.Objects {
		if mapObjectCollisionRadius(obj.Type) <= 0 {
			continue
		}

		x, z := w.ResolveMovement(obj.X-2, obj.Z, obj.X, obj.Z)
		if x == obj.X && z == obj.Z {
			t.Fatalf("movement should not enter object %s", obj.ID)
		}
		break
	}

	for _, resource := range w.ListResources() {
		x, z := w.ResolveMovement(resource.X-2, resource.Z, resource.X, resource.Z)
		if x == resource.X && z == resource.Z {
			t.Fatalf("movement should not enter resource %s", resource.ID)
		}
		break
	}
}
