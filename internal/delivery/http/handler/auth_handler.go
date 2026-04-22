package handler

//
//import (
//	"net/http"
//
//	"github.com/labstack/echo/v4"
//	authuc "github.com/n9d3/openworld/internal/usecase/auth"
//)
//
//type AuthHandler struct {
//}
//
//func (h *AuthHandler) Login(c echo.Context) error {
//	ctx := c.Request().Context()
//
//	req := new(request.LoginRequest)
//	if err := c.Bind(req); err != nil {
//		return echo.NewHTTPError(http.StatusBadRequest, "invalid request")
//	}
//
//	resp, err := h.Login.Execute(ctx, req.Username, req.Password)
//	if err != nil {
//		return err
//	}
//
//	return c.JSON(http.StatusOK, resp)
//}
