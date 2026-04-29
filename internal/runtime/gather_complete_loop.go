package runtime

import (
	"context"
	"time"

	"github.com/rs/zerolog"

	"github.com/n9d3/openworld/internal/delivery/websocket"
	actiondomain "github.com/n9d3/openworld/internal/domain/action"
	inventorydomain "github.com/n9d3/openworld/internal/domain/inventory"
	"github.com/n9d3/openworld/internal/domain/world"
	"github.com/n9d3/openworld/internal/shared/jsonutil"
)

type GatherCompleteLoop struct {
	Logger        zerolog.Logger
	ActionStore   actiondomain.Store
	InventoryRepo inventorydomain.Repository
	World         *world.World
	Hub           *websocket.Hub
	State         *websocket.StateStore
}

func (l *GatherCompleteLoop) Run(ctx context.Context) {
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()

	l.Logger.Info().Msg("gather complete loop started")

	for {
		select {
		case <-ctx.Done():
			l.Logger.Info().Msg("gather complete loop stopped")
			return

		case now := <-ticker.C:
			l.step(ctx, now)
		}
	}
}

func (l *GatherCompleteLoop) step(ctx context.Context, now time.Time) {
	actions := l.ActionStore.List()

	for _, a := range actions {
		if a.Type != actiondomain.TypeGather {
			continue
		}

		if now.Before(a.EndAt) {
			continue
		}

		l.completeGather(ctx, a)
		l.ActionStore.Clear(a.PlayerID)
	}
}

func (l *GatherCompleteLoop) completeGather(ctx context.Context, a actiondomain.Action) {
	resource, ok := l.World.GetResource(a.ResourceID)
	if !ok || !resource.Active {
		return
	}

	pos, ok := l.State.GetPosition(a.PlayerID)
	if !ok {
		return
	}

	dx := pos.X - resource.X
	dz := pos.Z - resource.Z

	if dx*dx+dz*dz >= 4 {
		l.Logger.Debug().
			Str("playerID", a.PlayerID).
			Str("resourceID", a.ResourceID).
			Msg("gather canceled: player too far")
		return
	}
	
	if !l.World.RemoveResource(a.ResourceID) {
		return
	}

	for _, drop := range resource.Drops {
		qty := int(drop.Qty)
		if qty <= 0 {
			continue
		}

		if err := l.InventoryRepo.AddItem(ctx, a.PlayerID, string(drop.ItemID), qty); err != nil {
			l.Logger.Error().
				Err(err).
				Str("playerID", a.PlayerID).
				Str("resourceID", a.ResourceID).
				Msg("add gather item failed")
			return
		}
	}

	inv, err := l.InventoryRepo.List(ctx, a.PlayerID)
	if err != nil {
		l.Logger.Error().Err(err).Str("playerID", a.PlayerID).Msg("list inventory failed")
		return
	}

	l.Hub.SendTo(a.PlayerID, websocket.MustMessage(websocket.Message{
		Type: websocket.MessageTypeInventoryUpdated,
		Data: jsonutil.MustRawMessage(inv),
	}))

	l.Hub.BroadcastAll(websocket.MustMessage(websocket.Message{
		Type: websocket.MessageTypeResourceRemoved,
		Data: jsonutil.MustRawMessage(map[string]any{
			"id":   resource.ID,
			"type": resource.Type,
		}),
	}))
}
