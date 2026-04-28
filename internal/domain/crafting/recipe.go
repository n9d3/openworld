package crafting

import "github.com/n9d3/openworld/internal/domain/inventory"

type RecipeID string

type Ingredient struct {
	ItemID inventory.ItemID
	Qty    int
}

type Recipe struct {
	ID  RecipeID
	In  []Ingredient
	Out []Ingredient
}
