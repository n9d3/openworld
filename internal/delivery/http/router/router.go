package router

import (
	"github.com/labstack/echo/v4"

	"github.com/n9d3/openworld/internal/delivery/http/handler"
	"github.com/n9d3/openworld/internal/delivery/websocket"
)

type Handlers struct {
	Auth   *handler.AuthHandler
	Player *handler.PlayerHandler
	Recipe *handler.RecipeHandler
	WS     *websocket.Handler
}

type Middlewares struct {
	Auth echo.MiddlewareFunc
}

func RegisterRoutes(e *echo.Echo, h *Handlers, m *Middlewares) {
	api := e.Group("/api/v1")

	auth := api.Group("/auth")
	auth.POST("/login", h.Auth.Login)

	player := api.Group("/players")
	player.Use(m.Auth)
	player.POST("", h.Player.Create)
	player.GET("/me", h.Player.GetMe)

	recipe := api.Group("/recipes")
	recipe.GET("", h.Recipe.List)

	e.GET("/ws", h.WS.Connect)
}
