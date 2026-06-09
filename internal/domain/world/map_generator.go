package world

import (
	"fmt"
	"math"
	"math/rand"
)

const (
	mapGridRadius        = 5
	mapSeed              = 42
	objectBufferTiles    = 1
	resourceBufferTiles  = 1
	mapObjectMinDistance = 2.5
)

type mapRNG struct {
	r *rand.Rand
}

func newMapRNG(seed int64) mapRNG {
	return mapRNG{r: rand.New(rand.NewSource(seed))}
}

func (rng mapRNG) float64() float64 {
	return rng.r.Float64()
}

func (rng mapRNG) intn(n int) int {
	return rng.r.Intn(n)
}

func (rng mapRNG) pick(cells [][2]int) [2]int {
	if len(cells) == 0 {
		return [2]int{0, 0}
	}
	return cells[rng.intn(len(cells))]
}

func (rng mapRNG) jitter(tileSize float64) (float64, float64) {
	half := tileSize * 0.32
	return (rng.float64()*2 - 1) * half, (rng.float64()*2 - 1) * half
}

func GenerateMapSnapshot() MapSnapshot {
	gen := newMapGenerator(mapSeed)
	s := gen.build()
	s.buildTileIndex()
	return s
}

type mapGenerator struct {
	seed   int64
	rng    mapRNG
	grid   terrainGrid
	placed [][2]float64
}

func newMapGenerator(seed int64) mapGenerator {
	return mapGenerator{
		seed: seed,
		rng:  newMapRNG(seed),
		grid: newTerrainGrid(mapTileSize, mapGridRadius),
	}
}

func (g *mapGenerator) build() MapSnapshot {
	snapshot := MapSnapshot{
		TileSize: mapTileSize,
		Tiles:    make([]MapTile, 0, 256),
		Objects:  make([]MapObject, 0, 128),
	}

	riverCoords, pathCoords, bridgeCoord := g.layoutNetworks()
	g.grid.bridgeCoord = bridgeCoord

	riverTypes, riverConnections := g.classifyPath(riverCoords, riverTileSet())
	pathTypes, pathConnections := g.classifyPath(pathCoords, pathTileSet())

	for _, coord := range riverCoords {
		g.grid.setKind(coord[0], coord[1], terrainRiver)
	}
	for _, coord := range pathCoords {
		if g.grid.kindAt(coord[0], coord[1]) == terrainGrass {
			g.grid.setKind(coord[0], coord[1], terrainPath)
		}
	}
	g.grid.setKind(bridgeCoord[0], bridgeCoord[1], terrainBridge)

	for gz := -mapGridRadius; gz <= mapGridRadius; gz++ {
		for gx := -mapGridRadius; gx <= mapGridRadius; gx++ {
			key := [2]int{gx, gz}
			x, z := gridToWorld(gx, gz)
			tiles := resolveGridTiles(
				key,
				bridgeCoord,
				riverTypes,
				riverConnections,
				pathTypes,
				pathConnections,
			)

			for i, tile := range tiles {
				scale := mapTileScale
				if tile.Type == MapTileBridge {
					scale = mapBridgeScale
				}

				snapshot.Tiles = append(snapshot.Tiles, MapTile{
					ID:          fmt.Sprintf("tile_%d_%d_%d", gx, gz, i),
					Type:        tile.Type,
					GridX:       gx,
					GridZ:       gz,
					X:           x,
					Z:           z,
					Connections: tile.Connections,
					Rotation:    0,
					Scale:       scale,
				})
			}
		}
	}

	g.addForestClusters(&snapshot)
	g.addRockClusters(&snapshot)
	g.addCampArea(&snapshot)
	g.addMountainRing(&snapshot)
	g.addGroundDetails(&snapshot)

	return snapshot
}

func (g *mapGenerator) layoutNetworks() (river [][2]int, path [][2]int, bridge [2]int) {
	bridge = [2]int{-2, -1}

	river = buildRiverNetwork(bridge, mapGridRadius)
	path = buildPathNetwork(bridge, mapGridRadius)

	return river, path, bridge
}

func buildRiverNetwork(bridge [2]int, radius int) [][2]int {
	coords := make([][2]int, 0, 48)
	add := func(gx, gz int) {
		coord := [2]int{gx, gz}
		for _, existing := range coords {
			if existing == coord {
				return
			}
		}
		if gx < -radius || gx > radius || gz < -radius || gz > radius {
			return
		}
		coords = append(coords, coord)
	}

	for gz := -radius; gz <= radius; gz++ {
		add(bridge[0], gz)
	}

	// Side branches are kept away from the crossing so the walkable road is
	// visually a road/bridge, not a long water channel.
	for gx := bridge[0] + 1; gx <= radius; gx++ {
		add(gx, bridge[1]+2)
	}
	add(radius, bridge[1]+3)

	return coords
}

func buildPathNetwork(bridge [2]int, radius int) [][2]int {
	coords := make([][2]int, 0, 16)
	add := func(gx, gz int) {
		coord := [2]int{gx, gz}
		for _, existing := range coords {
			if existing == coord {
				return
			}
		}
		if gx < -radius || gx > radius || gz < -radius || gz > radius {
			return
		}
		coords = append(coords, coord)
	}

	for gx := -radius; gx <= radius; gx++ {
		add(gx, bridge[1])
	}
	add(radius, bridge[1]+1)
	add(radius, bridge[1]+2)

	return coords
}

func pathTileSet() tileSet {
	return tileSet{
		Straight: MapTilePath,
		Bend:     MapTilePathBend,
		End:      MapTilePathEnd,
		Cross:    MapTilePathCross,
		Split:    MapTilePathSplit,
	}
}

func (g *mapGenerator) classifyPath(coords [][2]int, set tileSet) (map[[2]int]MapTileType, map[[2]int]string) {
	types := make(map[[2]int]MapTileType)
	connections := make(map[[2]int]string)
	applyConnectedPath(types, connections, coords, set)
	return types, connections
}

func (g *mapGenerator) tryPlaceObject(
	snapshot *MapSnapshot,
	id string,
	objType MapObjectType,
	x, z, rotation float64,
	scale float64,
	bufferTiles int,
) bool {
	if !g.grid.CanPlaceObjectAt(x, z, bufferTiles) {
		return false
	}
	for _, placed := range g.placed {
		dx := placed[0] - x
		dz := placed[1] - z
		if math.Hypot(dx, dz) < mapObjectMinDistance {
			return false
		}
	}

	snapshot.Objects = append(snapshot.Objects, MapObject{
		ID:       id,
		Type:     objType,
		X:        x,
		Z:        z,
		Rotation: rotation,
		Scale:    scale,
	})
	g.placed = append(g.placed, [2]float64{x, z})
	return true
}

func (g *mapGenerator) addForestClusters(snapshot *MapSnapshot) {
	treeTypes := []MapObjectType{MapObjectTreePine, MapObjectTreeOak, MapObjectTreeFat}
	clusterCenters := [][2]int{
		{-4, -4}, {-4, 4}, {4, -3}, {3, 4}, {-3, 3}, {4, 2},
	}

	for i, center := range clusterCenters {
		if g.grid.kindAt(center[0], center[1]) != terrainGrass {
			continue
		}
		cx, cz := gridToWorld(center[0], center[1])
		for j := 0; j < 4; j++ {
			angle := g.rng.float64() * math.Pi * 2
			radius := 2.5 + g.rng.float64()*5.5
			x := cx + math.Cos(angle)*radius
			z := cz + math.Sin(angle)*radius
			treeType := treeTypes[g.rng.intn(len(treeTypes))]
			scale := 0.92 + g.rng.float64()*0.22
			g.tryPlaceObject(
				snapshot,
				fmt.Sprintf("forest_%02d_%d", i, j),
				treeType,
				x, z,
				g.rng.float64()*math.Pi*2,
				scale,
				objectBufferTiles,
			)
		}
	}
}

func (g *mapGenerator) addRockClusters(snapshot *MapSnapshot) {
	candidates := g.grid.riverAdjacentGrassCells()
	if len(candidates) == 0 {
		candidates = g.grid.grassCells(objectBufferTiles)
	}

	placed := 0
	for attempt := 0; attempt < 64 && placed < 8; attempt++ {
		cell := g.rng.pick(candidates)
		x, z := gridToWorld(cell[0], cell[1])
		jx, jz := g.rng.jitter(mapTileSize)
		scale := 0.78 + g.rng.float64()*0.28
		if g.tryPlaceObject(
			snapshot,
			fmt.Sprintf("rock_%02d", placed),
			MapObjectRockLarge,
			x+jx, z+jz,
			g.rng.float64()*math.Pi*2,
			scale,
			objectBufferTiles,
		) {
			placed++
		}
	}
}

func (g *mapGenerator) addCampArea(snapshot *MapSnapshot) {
	campCell := [2]int{3, -3}
	if g.grid.kindAt(campCell[0], campCell[1]) != terrainGrass {
		for _, cell := range g.grid.grassCells(objectBufferTiles) {
			if cell[0] > 0 && cell[1] < 0 {
				campCell = cell
				break
			}
		}
	}

	cx, cz := gridToWorld(campCell[0], campCell[1])
	campObjects := []struct {
		t        MapObjectType
		dx, dz   float64
		rotation float64
		scale    float64
	}{
		{MapObjectTent, 3.5, -2.5, -0.45, 1.0},
		{MapObjectCampfire, 0, 0, 0, 0.95},
		{MapObjectLog, -2.5, 1.0, 1.3, 0.82},
		{MapObjectPathStone, 2.0, 2.5, 1.1, 0.88},
		{MapObjectPathStone, -1.5, -3.0, 2.2, 0.82},
	}

	for i, obj := range campObjects {
		g.tryPlaceObject(
			snapshot,
			fmt.Sprintf("camp_%02d", i),
			obj.t,
			cx+obj.dx, cz+obj.dz,
			obj.rotation,
			obj.scale,
			objectBufferTiles,
		)
	}
}

func (g *mapGenerator) addMountainRing(snapshot *MapSnapshot) {
	ring := []struct {
		x, z     float64
		rotation float64
		scale    float64
	}{
		{-48, 0, 0.3, 1.05},
		{48, 0, 1.1, 1.0},
		{0, 48, 2.5, 1.02},
		{0, -48, -0.6, 0.98},
		{-42, 38, 0.8, 0.95},
		{42, 38, 1.7, 1.0},
		{42, -38, -1.2, 0.92},
		{-42, -38, 2.2, 0.96},
	}

	for i, obj := range ring {
		g.tryPlaceObject(
			snapshot,
			fmt.Sprintf("mountain_%02d", i),
			MapObjectMountainHigh,
			obj.x, obj.z,
			obj.rotation,
			obj.scale,
			0,
		)
	}
}

func (g *mapGenerator) addGroundDetails(snapshot *MapSnapshot) {
	grassCells := g.grid.grassCells(objectBufferTiles)
	if len(grassCells) == 0 {
		return
	}

	placed := 0
	for attempt := 0; attempt < 180 && placed < 48; attempt++ {
		cell := g.rng.pick(grassCells)
		x, z := gridToWorld(cell[0], cell[1])
		jx, jz := g.rng.jitter(mapTileSize)

		objType := MapObjectGrass
		switch placed % 13 {
		case 0:
			objType = MapObjectBush
		case 1:
			objType = MapObjectFlowerYellow
		case 2:
			objType = MapObjectFlowerPurple
		case 3:
			objType = MapObjectRockSmall
		}

		scale := 0.72 + g.rng.float64()*0.28
		if g.tryPlaceObject(
			snapshot,
			fmt.Sprintf("detail_%02d", placed),
			objType,
			x+jx, z+jz,
			g.rng.float64()*math.Pi*2,
			scale,
			objectBufferTiles,
		) {
			placed++
		}
	}
}
