package websocket

import "encoding/json"

type Message struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data,omitempty"`
}

type PlayerMoveData struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	Z float64 `json:"z"`
}

type PlayerMovedData struct {
	PlayerID string  `json:"playerId"`
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
	Z        float64 `json:"z"`
}

type PlayerInputData struct {
	DX float64 `json:"dx"` // -1 ~ 1
	DZ float64 `json:"dz"` // -1 ~ 1
	DT float64 `json:"dt"` // 秒（delta time）
}
