package handler

import (
	"fmt"
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/n9d3/openworld/internal/delivery/http/request"
	authuc "github.com/n9d3/openworld/internal/usecase/auth"
)

type AuthHandler struct {
	LoginUC *authuc.LoginUsecase
}

func NewAuthHandler(loginUC *authuc.LoginUsecase) *AuthHandler {
	return &AuthHandler{
		LoginUC: loginUC,
	}
}

func (h *AuthHandler) Login(c echo.Context) error {
	ctx := c.Request().Context()

	req := new(request.LoginRequest)
	if err := c.Bind(req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request")
	}

	if req.Platform == "" || req.PlatformUserID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "missing platform or platformUserId")
	}

	resp, err := h.LoginUC.Execute(ctx, authuc.LoginInput{
		Platform:       req.Platform,
		PlatformUserID: req.PlatformUserID,
	})

	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	return c.JSON(http.StatusOK, resp)
}
