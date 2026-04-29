package crafting

import inventorydomain "github.com/n9d3/openworld/internal/domain/inventory"

type RecipeID string

type Recipe struct {
	ID  RecipeID     `json:"id"`
	In  []Ingredient `json:"in"`
	Out []Ingredient `json:"out"`
}

type Ingredient struct {
	ItemID inventorydomain.ItemID `json:"itemId"`
	Qty    int                    `json:"qty"`
}

func BuildRecipes(configs []RecipeConfig) map[RecipeID]Recipe {
	recipes := make(map[RecipeID]Recipe, len(configs))

	for _, cfg := range configs {
		recipes[cfg.ID] = Recipe{
			ID:  cfg.ID,
			In:  cfg.In,
			Out: cfg.Out,
		}
	}

	return recipes
}
