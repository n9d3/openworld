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

	newInv, err := u.InventoryRepo.ApplyChanges(
		ctx,
		in.PlayerID,
		toInventoryStacks(recipe.In),
		toInventoryStacks(recipe.Out),
	)
	if err != nil {
		if errors.Is(err, inventorydomain.ErrNotEnoughItems) {
			rawInv, listErr := u.InventoryRepo.List(ctx, in.PlayerID)
			if listErr != nil {
				return nil, listErr
			}

			return &Output{
				Success:   false,
				Inventory: rawInv,
			}, ErrNotEnoughItems
		}

		return nil, err
	}

	return &Output{
		Success:   true,
		Inventory: newInv,
	}, nil
}

func toInventoryStacks(items []crafting.Ingredient) []inventorydomain.ItemStack {
	result := make([]inventorydomain.ItemStack, 0, len(items))
	for _, item := range items {
		result = append(result, inventorydomain.ItemStack{
			ItemID: item.ItemID,
			Qty:    item.Qty,
		})
	}

	return result
}
