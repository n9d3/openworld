package craft

import (
	"context"
	"errors"

	"github.com/n9d3/openworld/internal/domain/crafting"
	inventorydomain "github.com/n9d3/openworld/internal/domain/inventory"
)

type Usecase struct {
	InventoryRepo inventorydomain.Repository
}

type Input struct {
	PlayerID string
	RecipeID string
}

type Output struct {
	Inventory map[string]int
	Success   bool
}

func NewCraftUsecase(repo inventorydomain.Repository) *Usecase {
	return &Usecase{
		InventoryRepo: repo,
	}
}

func (u *Usecase) Execute(ctx context.Context, in Input) (*Output, error) {
	recipe, ok := crafting.Recipes[crafting.RecipeID(in.RecipeID)]
	if !ok {
		return nil, errors.New("invalid recipe")
	}

	rawInv, err := u.InventoryRepo.List(ctx, in.PlayerID)
	if err != nil {
		return nil, err
	}

	inv := inventorydomain.NewInventoryFromMap(rawInv)

	// 檢查材料
	for _, ing := range recipe.In {
		if !inv.HasEnough(ing.ItemID, ing.Qty) {
			return &Output{Success: false}, nil
		}
	}

	// 扣材料
	for _, ing := range recipe.In {
		inv.Remove(ing.ItemID, ing.Qty)
		if err := u.InventoryRepo.AddItem(ctx, in.PlayerID, string(ing.ItemID), -ing.Qty); err != nil {
			return nil, err
		}
	}

	// 加產物
	for _, out := range recipe.Out {
		inv.Add(out.ItemID, out.Qty)
		if err := u.InventoryRepo.AddItem(ctx, in.PlayerID, string(out.ItemID), out.Qty); err != nil {
			return nil, err
		}
	}

	newInv, err := u.InventoryRepo.List(ctx, in.PlayerID)
	if err != nil {
		return nil, err
	}

	return &Output{
		Inventory: newInv,
		Success:   true,
	}, nil
}
