package config

import (
	"os"

	"gopkg.in/yaml.v3"

	"github.com/n9d3/openworld/internal/domain/crafting"
	inventorydomain "github.com/n9d3/openworld/internal/domain/inventory"
)

type rawConfig struct {
	Recipes []struct {
		ID  string    `yaml:"id"`
		In  []rawItem `yaml:"in"`
		Out []rawItem `yaml:"out"`
	} `yaml:"recipes"`
}

type rawItem struct {
	ItemID string `yaml:"itemId"`
	Qty    int    `yaml:"qty"`
}

func LoadRecipes(path string) ([]crafting.Recipe, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg rawConfig
	if err := yaml.Unmarshal(b, &cfg); err != nil {
		return nil, err
	}

	var result []crafting.Recipe

	for _, r := range cfg.Recipes {
		recipe := crafting.Recipe{
			ID: crafting.RecipeID(r.ID),
		}

		for _, in := range r.In {
			recipe.In = append(recipe.In, crafting.Ingredient{
				ItemID: inventorydomain.ItemID(in.ItemID),
				Qty:    in.Qty,
			})
		}

		for _, out := range r.Out {
			recipe.Out = append(recipe.Out, crafting.Ingredient{
				ItemID: inventorydomain.ItemID(out.ItemID),
				Qty:    out.Qty,
			})
		}

		result = append(result, recipe)
	}

	return result, nil
}
