package gather

import (
	"context"
	"time"

	cooldowndomain "github.com/n9d3/openworld/internal/domain/cooldown"
	inventorydomain "github.com/n9d3/openworld/internal/domain/inventory"
	"github.com/n9d3/openworld/internal/domain/world"
)

type Usecase struct {
	InventoryRepo inventorydomain.Repository
	World         *world.World
	CooldownStore cooldowndomain.Store
}

type Input struct {
	PlayerID string
	X        float64
	Z        float64
}

type Output struct {
	Inventory    map[string]int
	Gathered     bool
	ResourceID   string
	ResourceType string
	ItemID       string
}

func NewGatherUsecase(
	inventoryRepo inventorydomain.Repository,
	world *world.World,
	cooldownStore cooldowndomain.Store,
) *Usecase {
	return &Usecase{
		InventoryRepo: inventoryRepo,
		World:         world,
		CooldownStore: cooldownStore,
	}
}

func (u *Usecase) Execute(ctx context.Context, in Input) (*Output, error) {
	ok, _, err := u.CooldownStore.Allow(
		ctx,
		in.PlayerID,
		cooldowndomain.ActionGather,
		500*time.Millisecond,
	)
	if err != nil {
		return nil, err
	}
	if !ok {
		return &Output{Gathered: false}, nil
	}

	nodes := u.World.ListResources()

	for _, n := range nodes {
		dx := in.X - n.X
		dz := in.Z - n.Z

		if dx*dx+dz*dz >= 4 {
			continue
		}

		if !u.World.RemoveResource(n.ID) {
			continue
		}

		var firstItemID string

		for _, drop := range n.Drops {
			itemID := string(drop.ItemID)
			qty := int(drop.Qty)

			if qty <= 0 {
				continue
			}

			if firstItemID == "" {
				firstItemID = itemID
			}

			if err := u.InventoryRepo.AddItem(ctx, in.PlayerID, itemID, qty); err != nil {
				return nil, err
			}
		}

		inv, err := u.InventoryRepo.List(ctx, in.PlayerID)
		if err != nil {
			return nil, err
		}

		return &Output{
			Inventory:    inv,
			Gathered:     true,
			ResourceID:   n.ID,
			ResourceType: string(n.Type),
			ItemID:       firstItemID,
		}, nil
	}

	return &Output{
		Gathered: false,
	}, nil
}
