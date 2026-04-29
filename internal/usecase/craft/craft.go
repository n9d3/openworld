package craft

import (
	"context"
	"errors"

	"github.com/n9d3/openworld/internal/domain/crafting"
	inventorydomain "github.com/n9d3/openworld/internal/domain/inventory"
)

var (
	ErrRecipeNotFound = errors.New("recipe not found")
	ErrNotEnoughItems = errors.New("not enough items")
)

type Usecase struct {
	InventoryRepo inventorydomain.Repository
	RecipeRepo    crafting.Repository
}

type Input struct {
	PlayerID string
	RecipeID string
}

type Output struct {
	Success   bool
	Inventory map[string]int
}

func NewCraftUsecase(
	inventoryRepo inventorydomain.Repository,
	recipeRepo crafting.Repository,
) *Usecase {
	return &Usecase{
		InventoryRepo: inventoryRepo,
		RecipeRepo:    recipeRepo,
	}
}

func (u *Usecase) Execute(ctx context.Context, in Input) (*Output, error) {
	recipe, ok, err := u.RecipeRepo.Get(ctx, crafting.RecipeID(in.RecipeID))
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrRecipeNotFound
	}

	rawInv, err := u.InventoryRepo.List(ctx, in.PlayerID)
	if err != nil {
		return nil, err
	}

	inv := inventorydomain.NewInventoryFromMap(rawInv)

	for _, ing := range recipe.In {
		if !inv.HasEnough(ing.ItemID, ing.Qty) {
			return &Output{
				Success:   false,
				Inventory: rawInv,
			}, ErrNotEnoughItems
		}
	}

	for _, ing := range recipe.In {
		if err := u.InventoryRepo.RemoveItem(ctx, in.PlayerID, string(ing.ItemID), ing.Qty); err != nil {
			return nil, err
		}
	}

	for _, out := range recipe.Out {
		if err := u.InventoryRepo.AddItem(ctx, in.PlayerID, string(out.ItemID), out.Qty); err != nil {
			return nil, err
		}
	}

	newInv, err := u.InventoryRepo.List(ctx, in.PlayerID)
	if err != nil {
		return nil, err
	}

	return &Output{
		Success:   true,
		Inventory: newInv,
	}, nil
}
