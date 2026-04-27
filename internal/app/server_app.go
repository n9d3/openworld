package app

import (
	"context"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/rs/zerolog"
)

type ServerApp struct {
	Logger zerolog.Logger
	HTTP   *echo.Echo
	Addr   string
}

func (a *ServerApp) Run(ctx context.Context) error {
	errCh := make(chan error, 1)

	go func() {
		a.Logger.Info().Str("addr", a.Addr).Msg("dedicated server started")
		errCh <- a.HTTP.Start(a.Addr)
	}()

	select {
	case <-ctx.Done():
		a.Logger.Info().Msg("shutting down dedicated server")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		return a.HTTP.Shutdown(shutdownCtx)

	case err := <-errCh:
		return err
	}
}
