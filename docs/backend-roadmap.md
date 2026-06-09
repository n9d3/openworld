# OpenWorld Roadmap

Project direction: Godot 4 client + Go authoritative server for a 3D multiplayer open-world survival crafting game.

## Phase 0
- scaffold
- config / logger / db / redis
- migration
- api / gateway / worker startup
- healthz

## Phase 1
- auth
- player
- session

## Phase 2
- inventory
- item definitions

## Phase 3
- crafting

## Phase 4
- resource gathering

## Phase 5
- building

## Phase 6
- websocket realtime sync

## Phase 7
- Godot 4 client
- HTTP login / player creation from Godot
- WebSocket world sync from Godot
- 3D placeholders for players, trees, rocks, terrain

## Phase 8
- 3D world expansion
- terrain height / biomes
- Godot character controller and camera polish
- authored 3D assets / animations
- survival loops: hunger, thirst, stamina, health regen / damage
- multiplayer combat and server-side hit validation
- persistent buildings and claimed areas

## Phase 9
- cleanup jobs / stability / integration test
