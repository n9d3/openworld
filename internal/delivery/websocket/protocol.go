package websocket

import (
	"encoding/json"
	"math"
)

const (
	MessageTypePlayerInput = "player.input"
	MessageTypePlayerMoved = "player.moved"
)

func (h *Handler) handleMessage(c *Client, msg Message) {
	switch msg.Type {
	case MessageTypePlayerInput:
		h.handlePlayerInput(c, msg.Data)
	default:
		h.Logger.Debug().
			Str("type", msg.Type).
			Msg("unknown ws message type")
	}
}

func (h *Handler) handlePlayerInput(c *Client, raw json.RawMessage) {
	var in PlayerInputData
	if err := json.Unmarshal(raw, &in); err != nil {
		return
	}

	in.DX = clamp(in.DX, -1, 1)
	in.DZ = clamp(in.DZ, -1, 1)

	length := math.Sqrt(in.DX*in.DX + in.DZ*in.DZ)
	if length > 1 {
		in.DX /= length
		in.DZ /= length
	}

	h.State.SetInput(c.PlayerID, in.DX, in.DZ)
}

func clamp(v, min, max float64) float64 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func mustJSON(v any) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}
