package websocket

import (
	"context"
	"encoding/json"
	"math"

	gatheruc "github.com/n9d3/openworld/internal/usecase/gather"
)

const (
	MessageTypePlayerInput      = "player.input"
	MessageTypePlayerMoved      = "player.moved"
	MessageTypePlayerGather     = "player.gather"
	MessageTypeInventoryUpdated = "inventory.updated"
	MessageTypeResourceRemoved  = "resource.removed"
	MessageTypeResourceSpawned  = "resource.spawned"
)

func (h *Handler) handleMessage(c *Client, msg Message) {
	switch msg.Type {
	case MessageTypePlayerInput:
		h.handlePlayerInput(c, msg.Data)
	case MessageTypePlayerGather:
		h.handlePlayerGather(c)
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

func (h *Handler) handlePlayerGather(c *Client) {
	ctx := context.Background()

	cur, ok := h.State.GetPosition(c.PlayerID)
	if !ok {
		return
	}

	out, err := h.GatherUC.Execute(ctx, gatheruc.Input{
		PlayerID: c.PlayerID,
		X:        cur.X,
		Z:        cur.Z,
	})
	if err != nil {
		h.Logger.Error().Err(err).Str("playerID", c.PlayerID).Msg("gather failed")
		return
	}

	if !out.Gathered {
		return
	}

	invMsg, _ := json.Marshal(Message{
		Type: MessageTypeInventoryUpdated,
		Data: mustJSON(out.Inventory),
	})
	c.Send <- invMsg

	resourceMsg, _ := json.Marshal(Message{
		Type: MessageTypeResourceRemoved,
		Data: mustJSON(map[string]any{
			"id":   out.ResourceID,
			"type": out.ResourceType,
		}),
	})

	h.Hub.BroadcastAll(resourceMsg)
}
