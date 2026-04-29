package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/n9d3/openworld/internal/domain/crafting"
)

type RecipeHandler struct {
	RecipeRepo crafting.Repository
}

func NewRecipeHandler(recipeRepo crafting.Repository) *RecipeHandler {
	return &RecipeHandler{
		RecipeRepo: recipeRepo,
	}
}

func (h *RecipeHandler) List(c echo.Context) error {
	recipes, err := h.RecipeRepo.List(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]any{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]any{
		"recipes": recipes,
	})
}
