package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/n9d3/openworld/internal/delivery/http/request"
)

type PlayerHandler struct {
	//CreatePlayer *playeruc.CreatePlayerUsecase
	//GetProfile   *playeruc.GetProfileUsecase
}

func (h *PlayerHandler) Create(c echo.Context) error {
	ctx := c.Request().Context()

	req := new(request.CreatePlayerRequest)
	if err := c.Bind(req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request")
	}

	resp, err := h.CreatePlayer.Execute(ctx, req.Name)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, resp)
}

func (h *PlayerHandler) GetMe(c echo.Context) error {
	ctx := c.Request().Context()

	// TODO: 之後從 middleware 拿
	playerID := "demo-player-id"

	resp, err := h.GetProfile.Execute(ctx, playerID)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, resp)
}
