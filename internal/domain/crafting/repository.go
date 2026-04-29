package crafting

import "context"

type Repository interface {
	Get(ctx context.Context, id RecipeID) (Recipe, bool, error)
	List(ctx context.Context) ([]Recipe, error)
}
