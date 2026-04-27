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

	// 避免斜走變快
	length := math.Sqrt(in.DX*in.DX + in.DZ*in.DZ)
	if length > 1 {
		in.DX /= length
		in.DZ /= length
	}

	// 避免 client 傳超大 dt 加速
	if in.DT <= 0 || in.DT > 0.1 {
		in.DT = 0.05
	}

	cur, ok := h.State.GetPosition(c.PlayerID)
	if !ok {
		return
	}

	const speed = 5.0

	newX := cur.X + in.DX*speed*in.DT
	newZ := cur.Z + in.DZ*speed*in.DT

	// 🔥 重點：高度由 server 決定
	newY := h.World.GetHeight(newX, newZ)
	
	state := h.State.SetPosition(c.PlayerID, newX, newY, newZ)

	out, _ := json.Marshal(Message{
		Type: MessageTypePlayerMoved,
		Data: mustJSON(PlayerMovedData{
			PlayerID: state.PlayerID,
			X:        state.X,
			Y:        state.Y,
			Z:        state.Z,
		}),
	})

	h.Hub.BroadcastExcept(c.PlayerID, out)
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
