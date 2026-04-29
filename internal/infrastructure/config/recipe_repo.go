package config

import (
	"context"

	"github.com/n9d3/openworld/internal/domain/crafting"
)

type RecipeConfigRepo struct {
	recipes map[crafting.RecipeID]crafting.Recipe
}

func NewRecipeConfigRepo(recipes []crafting.Recipe) *RecipeConfigRepo {
	m := make(map[crafting.RecipeID]crafting.Recipe, len(recipes))
	for _, r := range recipes {
		m[r.ID] = r
	}
	return &RecipeConfigRepo{recipes: m}
}

func (r *RecipeConfigRepo) Get(ctx context.Context, id crafting.RecipeID) (crafting.Recipe, bool, error) {
	recipe, ok := r.recipes[id]
	return recipe, ok, nil
}

func (r *RecipeConfigRepo) List(ctx context.Context) ([]crafting.Recipe, error) {
	out := make([]crafting.Recipe, 0, len(r.recipes))
	for _, recipe := range r.recipes {
		out = append(out, recipe)
	}
	return out, nil
}
