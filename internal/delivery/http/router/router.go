package http

import "github.com/labstack/echo/v4"

func RegisterRoutes(e *echo.Echo) {
	api := e.Group("/api/v1")

	api.GET("/ping", func(c echo.Context) error { return c.String(200, "pong") })
	_ = api
}
