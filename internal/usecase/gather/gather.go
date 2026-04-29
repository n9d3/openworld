package gather

import (
	"context"
	"time"

	actiondomain "github.com/n9d3/openworld/internal/domain/action"
	inventorydomain "github.com/n9d3/openworld/internal/domain/inventory"
	"github.com/n9d3/openworld/internal/domain/world"
)

type Usecase struct {
	InventoryRepo inventorydomain.Repository
	World         *world.World
	ActionStore   actiondomain.Store
}

type Input struct {
	PlayerID string
	X        float64
	Z        float64

	EquippedTool string
}

type Output struct {
	Started      bool
	ResourceID   string
	ResourceType string
	DurationMs   int64
}

func NewGatherUsecase(
	inventoryRepo inventorydomain.Repository,
	world *world.World,
	actionStore actiondomain.Store,
) *Usecase {
	return &Usecase{
		InventoryRepo: inventoryRepo,
		World:         world,
		ActionStore:   actionStore,
	}
}

func (u *Usecase) Execute(ctx context.Context, in Input) (*Output, error) {
	nodes := u.World.ListResources()

	var target *world.ResourceNode

	for _, n := range nodes {
		dx := in.X - n.X
		dz := in.Z - n.Z

		if dx*dx+dz*dz >= 4 {
			continue
		}

		cp := n
		target = &cp
		break
	}

	if target == nil {
		return &Output{Started: false}, nil
	}
	
	if target.RequiredTool != "" && in.EquippedTool != target.RequiredTool {
		return &Output{Started: false}, nil
	}

	duration := target.BaseGatherDuration
	if duration <= 0 {
		duration = 1500 * time.Millisecond
	}

	if target.PreferredTool != "" &&
		in.EquippedTool == target.PreferredTool &&
		target.ToolGatherDuration > 0 {
		duration = target.ToolGatherDuration
	}

	now := time.Now()

	ok := u.ActionStore.Start(actiondomain.Action{
		PlayerID:   in.PlayerID,
		Type:       actiondomain.TypeGather,
		ResourceID: target.ID,
		StartAt:    now,
		EndAt:      now.Add(duration),
	})
	if !ok {
		return &Output{Started: false}, nil
	}

	return &Output{
		Started:      true,
		ResourceID:   target.ID,
		ResourceType: string(target.Type),
		DurationMs:   duration.Milliseconds(),
	}, nil
}
