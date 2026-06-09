package world

import (
	"math"
	"strings"
)

type MapTileType string

const (
	MapTileGrass      MapTileType = "ground_grass"
	MapTilePath       MapTileType = "ground_path"
	MapTilePathBend   MapTileType = "ground_path_bend"
	MapTilePathEnd    MapTileType = "ground_path_end"
	MapTilePathCross  MapTileType = "ground_path_cross"
	MapTilePathSplit  MapTileType = "ground_path_split"
	MapTileRiver      MapTileType = "ground_river"
	MapTileRiverBend  MapTileType = "ground_river_bend"
	MapTileRiverEnd   MapTileType = "ground_river_end"
	MapTileRiverCross MapTileType = "ground_river_cross"
	MapTileRiverSplit MapTileType = "ground_river_split"
	MapTileBridge     MapTileType = "bridge"
)

type MapObjectType string

const (
	MapObjectTreePine     MapObjectType = "tree_pine"
	MapObjectTreeOak      MapObjectType = "tree_oak"
	MapObjectTreeFat      MapObjectType = "tree_fat"
	MapObjectRockLarge    MapObjectType = "rock_large"
	MapObjectRockSmall    MapObjectType = "rock_small"
	MapObjectMountainHigh MapObjectType = "mountain_high"
	MapObjectGrass        MapObjectType = "grass"
	MapObjectGrassLarge   MapObjectType = "grass_large"
	MapObjectFlowerYellow MapObjectType = "flower_yellow"
	MapObjectFlowerPurple MapObjectType = "flower_purple"
	MapObjectBush         MapObjectType = "bush"
	MapObjectLog          MapObjectType = "log"
	MapObjectCampfire     MapObjectType = "campfire"
	MapObjectTent         MapObjectType = "tent"
	MapObjectPathStone    MapObjectType = "path_stone"
)

type MapTile struct {
	ID          string      `json:"id"`
	Type        MapTileType `json:"type"`
	GridX       int         `json:"gridX"`
	GridZ       int         `json:"gridZ"`
	X           float64     `json:"x"`
	Z           float64     `json:"z"`
	Connections string      `json:"connections,omitempty"`
	Rotation    float64     `json:"rotation"`
	Scale       float64     `json:"scale"`
}

type MapObject struct {
	ID       string        `json:"id"`
	Type     MapObjectType `json:"type"`
	X        float64       `json:"x"`
	Z        float64       `json:"z"`
	Rotation float64       `json:"rotation"`
	Scale    float64       `json:"scale"`
}

type MapSnapshot struct {
	TileSize  float64              `json:"tileSize"`
	Tiles     []MapTile            `json:"tiles"`
	Objects   []MapObject          `json:"objects"`
	tileIndex map[[2]int][]MapTile // built once after generation, not serialised
}

func (s *MapSnapshot) buildTileIndex() {
	s.tileIndex = make(map[[2]int][]MapTile, len(s.Tiles))
	for _, t := range s.Tiles {
		key := [2]int{t.GridX, t.GridZ}
		s.tileIndex[key] = append(s.tileIndex[key], t)
	}
}

func (s MapSnapshot) tilesAt(gx, gz int) []MapTile {
	if s.tileIndex != nil {
		return s.tileIndex[[2]int{gx, gz}]
	}
	var result []MapTile
	for _, t := range s.Tiles {
		if t.GridX == gx && t.GridZ == gz {
			result = append(result, t)
		}
	}
	return result
}

const (
	mapTileSize    = 10.0
	mapTileScale   = 10.2
	mapBridgeScale = 10.2
)

type resolvedTile struct {
	Type        MapTileType
	Connections string
}

func resolveGridTiles(
	key [2]int,
	bridgeCoord [2]int,
	riverTypes map[[2]int]MapTileType,
	riverConnections map[[2]int]string,
	pathTypes map[[2]int]MapTileType,
	pathConnections map[[2]int]string,
) []resolvedTile {
	riverConn := riverConnections[key]
	pathConn := pathConnections[key]

	if key == bridgeCoord {
		tiles := make([]resolvedTile, 0, 3)
		if riverConn != "" {
			tiles = append(tiles, resolvedTile{Type: classifyTile(riverConn, riverTileSet()), Connections: riverConn})
		}
		if pathConn != "" {
			tiles = append(tiles, resolvedTile{Type: classifyTile(pathConn, pathTileSet()), Connections: pathConn})
		}
		tiles = append(tiles, resolvedTile{Type: MapTileBridge, Connections: "EW"})
		return tiles
	}

	switch {
	case riverConn != "" && pathConn != "":
		merged := mergeConnectionMask(riverConn, pathConn)
		return []resolvedTile{{Type: classifyTile(merged, riverTileSet()), Connections: merged}}
	case riverConn != "":
		return []resolvedTile{{Type: riverTypes[key], Connections: riverConn}}
	case pathConn != "":
		return []resolvedTile{{Type: pathTypes[key], Connections: pathConn}}
	default:
		return []resolvedTile{{Type: MapTileGrass, Connections: ""}}
	}
}

func riverTileSet() tileSet {
	return tileSet{
		Straight: MapTileRiver,
		Bend:     MapTileRiverBend,
		End:      MapTileRiverEnd,
		Cross:    MapTileRiverCross,
		Split:    MapTileRiverSplit,
	}
}

func mergeConnectionMask(left, right string) string {
	mask := ""
	for _, direction := range []string{"N", "E", "S", "W"} {
		if strings.Contains(left, direction) || strings.Contains(right, direction) {
			mask += direction
		}
	}
	return mask
}

func classifyTile(mask string, set tileSet) MapTileType {
	north := strings.Contains(mask, "N")
	east := strings.Contains(mask, "E")
	south := strings.Contains(mask, "S")
	west := strings.Contains(mask, "W")
	return classifyConnections(north, east, south, west, set)
}

func gridToWorld(gx, gz int) (float64, float64) {
	return float64(gx) * mapTileSize, float64(gz) * mapTileSize
}

func (snapshot MapSnapshot) BlocksResourceAt(x, z float64) bool {
	gx := int(math.Round(x / snapshot.TileSize))
	gz := int(math.Round(z / snapshot.TileSize))
	return snapshot.resourceBlockedCells()[[2]int{gx, gz}]
}

func (snapshot MapSnapshot) CanPlaceResourceAt(x, z float64) bool {
	return !snapshot.BlocksResourceAt(x, z)
}

func (snapshot MapSnapshot) resourceBlockedCells() map[[2]int]bool {
	base := blockedGridsFromTiles(snapshot.Tiles)
	return expandBlockedTiles(base, resourceBufferTiles)
}

func blockedGridsFromTiles(tiles []MapTile) map[[2]int]bool {
	blocked := make(map[[2]int]bool)
	for _, tile := range tiles {
		if tile.Type != MapTileGrass {
			blocked[[2]int{tile.GridX, tile.GridZ}] = true
		}
	}
	return blocked
}

func expandBlockedTiles(blocked map[[2]int]bool, margin int) map[[2]int]bool {
	if margin <= 0 {
		return blocked
	}

	expanded := make(map[[2]int]bool, len(blocked)*((margin*2+1)*(margin*2+1)))
	for coord := range blocked {
		for dx := -margin; dx <= margin; dx++ {
			for dz := -margin; dz <= margin; dz++ {
				expanded[[2]int{coord[0] + dx, coord[1] + dz}] = true
			}
		}
	}

	return expanded
}

type tileSet struct {
	Straight MapTileType
	Bend     MapTileType
	End      MapTileType
	Cross    MapTileType
	Split    MapTileType
}

func applyConnectedPath(types map[[2]int]MapTileType, connections map[[2]int]string, path [][2]int, set tileSet) {
	pathSet := make(map[[2]int]bool, len(path))
	for _, p := range path {
		pathSet[p] = true
	}

	for _, p := range path {
		north := pathSet[[2]int{p[0], p[1] - 1}]
		east := pathSet[[2]int{p[0] + 1, p[1]}]
		south := pathSet[[2]int{p[0], p[1] + 1}]
		west := pathSet[[2]int{p[0] - 1, p[1]}]
		connections[p] = connectionMask(north, east, south, west)
		types[p] = classifyConnections(north, east, south, west, set)
	}
}

func classifyConnections(north, east, south, west bool, set tileSet) MapTileType {
	count := boolCount(north, east, south, west)

	switch {
	case count <= 1:
		return set.End
	case count >= 4:
		return set.Cross
	case count == 3:
		return set.Split
	case north && south && !east && !west:
		return set.Straight
	case east && west && !north && !south:
		return set.Straight
	default:
		return set.Bend
	}
}

func connectionMask(north, east, south, west bool) string {
	mask := ""
	if north {
		mask += "N"
	}
	if east {
		mask += "E"
	}
	if south {
		mask += "S"
	}
	if west {
		mask += "W"
	}
	return mask
}

func boolCount(values ...bool) int {
	count := 0
	for _, v := range values {
		if v {
			count++
		}
	}
	return count
}
