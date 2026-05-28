package app

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/rs/zerolog"
)

type GatewayApp struct {
	Logger zerolog.Logger
	Server *http.Server
}

func (a *GatewayApp) Run(ctx context.Context) error {
	errCh := make(chan error, 1)

	go func() {
		a.Logger.Info().Str("addr", a.Server.Addr).Msg("gateway started")
		errCh <- a.Server.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		a.Logger.Info().Msg("shutting down gateway")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		return a.Server.Shutdown(shutdownCtx)

	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}
