package websocket

import "encoding/json"

const (
	// generic
	MessageTypeError = "error"

	// player
	MessageTypePlayerInput    = "player.input"
	MessageTypePlayerMoved    = "player.moved"
	MessageTypePlayerGather   = "player.gather"
	MessageTypePlayerJoined   = "player.joined"
	MessageTypePlayerLeft     = "player.left"
	MessageTypePlayerCraft    = "player.craft"
	MessageTypePlayerEquip    = "player.equip"
	MessageTypePlayerEquipped = "player.equipped"

	// inventory
	MessageTypeInventorySnapshot = "inventory.snapshot"
	MessageTypeInventoryUpdated  = "inventory.updated"

	// resource
	MessageTypeResourceSnapshot = "resource.snapshot"
	MessageTypeResourceRemoved  = "resource.removed"
	MessageTypeResourceSpawned  = "resource.spawned"

	// gather
	MessageTypeGatherStarted = "gather.started"
	MessageTypeGatherCancel  = "gather.cancel"
)

type Message struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data,omitempty"`
}

type PlayerInputData struct {
	DX float64 `json:"dx"`
	DZ float64 `json:"dz"`
}

type PlayerMovedData struct {
	PlayerID string  `json:"playerId"`
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
	Z        float64 `json:"z"`
}

type GatherData struct {
	X float64 `json:"x"`
	Z float64 `json:"z"`
}

func MustMessage(msg Message) []byte {
	b, _ := json.Marshal(msg)
	return b
}
