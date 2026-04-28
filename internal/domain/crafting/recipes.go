package crafting

import "github.com/n9d3/openworld/internal/domain/inventory"

var Recipes = map[RecipeID]Recipe{
	"axe": {
		ID: "axe",
		In: []Ingredient{
			{ItemID: inventory.ItemID("wood"), Qty: 3},
			{ItemID: inventory.ItemID("stone"), Qty: 2},
		},
		Out: []Ingredient{
			{ItemID: inventory.ItemID("axe"), Qty: 1},
		},
	},
}
