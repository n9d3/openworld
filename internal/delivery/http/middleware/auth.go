package middleware

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"

	jwtinfra "github.com/n9d3/openworld/internal/infrastructure/security/jwt"
)

func AuthMiddleware(jwtSvc *jwtinfra.Service) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				return echo.NewHTTPError(http.StatusUnauthorized, "missing authorization header")
			}

			const prefix = "Bearer "
			if !strings.HasPrefix(authHeader, prefix) {
				return echo.NewHTTPError(http.StatusUnauthorized, "invalid authorization header")
			}

			token := strings.TrimSpace(strings.TrimPrefix(authHeader, prefix))
			if token == "" {
				return echo.NewHTTPError(http.StatusUnauthorized, "missing token")
			}

			claims, err := jwtSvc.Parse(token)
			if err != nil {
				return echo.NewHTTPError(http.StatusUnauthorized, "invalid token")
			}

			c.Set("accountID", claims.AccountID)
			c.Set("playerID", claims.PlayerID)

			return next(c)
		}
	}
}
