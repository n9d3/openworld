package gather

import (
	"context"
	"time"

	inventorydomain "github.com/n9d3/openworld/internal/domain/inventory"
	"github.com/n9d3/openworld/internal/domain/world"
)

type Usecase struct {
	InventoryRepo inventorydomain.Repository
	World         *world.World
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
}

func NewGatherUsecase(
	inventoryRepo inventorydomain.Repository,
	world *world.World,
) *Usecase {
	return &Usecase{
		InventoryRepo: inventoryRepo,
		World:         world,
	}
}

func (u *Usecase) Execute(ctx context.Context, in Input) (*Output, error) {
	nodes := u.World.ListResources()

	for _, n := range nodes {
		dx := in.X - n.X
		dz := in.Z - n.Z

		if dx*dx+dz*dz >= 4 {
			continue
		}

		if !u.World.RemoveResource(n.ID, 10*time.Second) {
			continue
		}

		if err := u.InventoryRepo.AddItem(ctx, in.PlayerID, n.Type, 1); err != nil {
			return nil, err
		}

		inv, err := u.InventoryRepo.List(ctx, in.PlayerID)
		if err != nil {
			return nil, err
		}

		return &Output{
			Inventory:    inv,
			Gathered:     true,
			ResourceID:   n.ID,
			ResourceType: n.Type,
		}, nil
	}

	return &Output{
		Gathered: false,
	}, nil
}
