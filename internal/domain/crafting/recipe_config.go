package crafting

import inventorydomain "github.com/n9d3/openworld/internal/domain/inventory"

type RecipeConfig struct {
	ID  RecipeID
	In  []Ingredient
	Out []Ingredient
}

var DefaultRecipeConfigs = []RecipeConfig{
	{
		ID: "axe",
		In: []Ingredient{
			{ItemID: inventorydomain.ItemID("wood"), Qty: 3},
			{ItemID: inventorydomain.ItemID("stone"), Qty: 2},
		},
		Out: []Ingredient{
			{ItemID: inventorydomain.ItemID("axe"), Qty: 1},
		},
	},
}
