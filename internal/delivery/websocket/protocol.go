package websocket

import (
	"context"
	"encoding/json"
	"fmt"
	"math"

	"github.com/n9d3/openworld/internal/shared/jsonutil"
	"github.com/n9d3/openworld/internal/usecase/craft"
	gatheruc "github.com/n9d3/openworld/internal/usecase/gather"
)

func (h *Handler) handleMessage(c *Client, msg Message) {
	switch msg.Type {
	case MessageTypePlayerInput:
		h.handlePlayerInput(c, msg.Data)
	case MessageTypePlayerGather:
		h.handlePlayerGather(c)
	case MessageTypePlayerCraft:
		fmt.Println("received craft message:", string(msg.Data))
		h.handlePlayerCraft(c, msg.Data)
	case MessageTypePlayerEquip:
		h.handlePlayerEquip(c, msg.Data)
	case MessageTypeGatherCancel:
		h.handlePlayerGatherCancel(c)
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

func (h *Handler) handlePlayerGather(c *Client) {
	ctx := context.Background()

	cur, ok := h.State.GetPosition(c.PlayerID)
	if !ok {
		return
	}

	equippedTool := h.State.GetEquipped(c.PlayerID, "tool")

	out, err := h.GatherUC.Execute(ctx, gatheruc.Input{
		PlayerID:     c.PlayerID,
		X:            cur.X,
		Z:            cur.Z,
		EquippedTool: equippedTool,
	})
	if err != nil {
		h.Logger.Error().Err(err).Str("playerID", c.PlayerID).Msg("gather failed")
		return
	}

	if !out.Started {
		return
	}

	c.Send <- MustMessage(Message{
		Type: MessageTypeGatherStarted,
		Data: jsonutil.MustRawMessage(map[string]any{
			"resourceId":   out.ResourceID,
			"resourceType": out.ResourceType,
			"durationMs":   out.DurationMs,
		}),
	})
}

func (h *Handler) handlePlayerCraft(c *Client, raw json.RawMessage) {
	var req struct {
		RecipeID string `json:"recipeId"`
	}

	if err := json.Unmarshal(raw, &req); err != nil {
		h.Hub.SendError(c.PlayerID, "invalid craft payload")
		return
	}

	out, err := h.CraftUC.Execute(context.Background(), craft.Input{
		PlayerID: c.PlayerID,
		RecipeID: req.RecipeID,
	})
	if err != nil {
		h.Hub.SendError(c.PlayerID, err.Error())
		return
	}

	if !out.Success {
		h.Hub.SendError(c.PlayerID, "craft failed")
		return
	}

	h.Hub.SendTo(c.PlayerID, MustMessage(Message{
		Type: MessageTypeInventoryUpdated,
		Data: jsonutil.MustRawMessage(out.Inventory),
	}))
}

func (h *Handler) handlePlayerGatherCancel(c *Client) {
	if h.ActionStore == nil {
		return
	}

	h.ActionStore.Clear(c.PlayerID)
}

func (h *Handler) handlePlayerEquip(c *Client, raw json.RawMessage) {
	ctx := context.Background()

	var req struct {
		Slot   string `json:"slot"`
		ItemID string `json:"itemId"`
	}

	if err := json.Unmarshal(raw, &req); err != nil {
		return
	}

	if req.Slot == "" || req.ItemID == "" {
		return
	}

	inv, err := h.InventoryRepo.List(ctx, c.PlayerID)
	if err != nil {
		return
	}

	if inv[req.ItemID] <= 0 {
		return
	}

	state := h.State.SetEquip(c.PlayerID, req.Slot, req.ItemID)

	h.Hub.BroadcastAll(MustMessage(Message{
		Type: MessageTypePlayerEquipped,
		Data: jsonutil.MustRawMessage(map[string]any{
			"playerId": state.PlayerID,
			"slot":     req.Slot,
			"itemId":   req.ItemID,
		}),
	}))
}
