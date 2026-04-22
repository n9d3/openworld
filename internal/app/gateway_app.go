package app

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/rs/zerolog"
)

type GatewayApp struct {
	Logger zerolog.Logger
	Server *http.Server
}

func (a *GatewayApp) Run(ctx context.Context) error {
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = a.Server.Shutdown(shutdownCtx)
	}()
	a.Logger.Info().Str("addr", a.Server.Addr).Msg("gateway app started")
	return a.Server.ListenAndServe()
}

func Addr(host string, port int) string {
	return fmt.Sprintf("%s:%d", host, port)
}
