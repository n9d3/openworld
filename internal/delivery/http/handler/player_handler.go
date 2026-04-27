package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/n9d3/openworld/internal/delivery/http/request"
	playeruc "github.com/n9d3/openworld/internal/usecase/player"
)

type PlayerHandler struct {
	CreatePlayer *playeruc.CreatePlayerUsecase
	GetProfile   *playeruc.GetProfileUsecase
}

func NewPlayerHandler(
	createPlayer *playeruc.CreatePlayerUsecase,
	getProfile *playeruc.GetProfileUsecase,
) *PlayerHandler {
	return &PlayerHandler{
		CreatePlayer: createPlayer,
		GetProfile:   getProfile,
	}
}

func (h *PlayerHandler) Create(c echo.Context) error {
	ctx := c.Request().Context()

	req := new(request.CreatePlayerRequest)
	if err := c.Bind(req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request")
	}

	// 先用 query 測，等 auth middleware 完成後再從 token 拿 accountID
	accountID := c.Get("accountID").(string)
	if accountID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "missing accountId")
	}

	resp, err := h.CreatePlayer.Execute(ctx, playeruc.CreatePlayerInput{
		AccountID: accountID,
		Name:      req.Name,
	})
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, resp)
}

func (h *PlayerHandler) GetMe(c echo.Context) error {
	ctx := c.Request().Context()

	playerID := c.Get("playerID").(string)
	if playerID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "missing playerId")
	}

	resp, err := h.GetProfile.Execute(ctx, playeruc.GetProfileInput{
		PlayerID: playerID,
	})
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, resp)
}
