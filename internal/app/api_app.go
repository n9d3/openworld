package app

import (
	"context"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/rs/zerolog"
)

type APIApp struct {
	Logger zerolog.Logger
	Server *echo.Echo
	Addr   string
}

func (a *APIApp) Run(ctx context.Context) error {
	errCh := make(chan error, 1)

	go func() {
		a.Logger.Info().Str("addr", a.Addr).Msg("api server started")
		errCh <- a.Server.Start(a.Addr)
	}()

	select {
	case <-ctx.Done():
		a.Logger.Info().Msg("shutting down api server")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		return a.Server.Shutdown(shutdownCtx)

	case err := <-errCh:
		return err
	}
}
