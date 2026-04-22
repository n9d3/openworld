package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/n9d3/openworld/internal/app"
	"github.com/n9d3/openworld/internal/bootstrap"
	ws "github.com/n9d3/openworld/internal/delivery/websocket"
)

func main() {
	ctx, cancel := bootstrap.SignalContext()
	defer cancel()

	res, err := bootstrap.NewResources(ctx, "gateway")
	if err != nil {
		panic(fmt.Errorf("new resources: %w", err))
	}
	defer func() {
		if err := res.Close(); err != nil {
			res.Logger.Error().Err(err).Msg("close resources failed")
		}
	}()

	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", res.Config.Gateway.Port),
		Handler:           ws.NewMux(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	gatewayApp := &app.GatewayApp{
		Logger: res.Logger,
		Server: server,
	}

	if err := gatewayApp.Run(ctx); err != nil && err != http.ErrServerClosed {
		res.Logger.Fatal().Err(err).Msg("gateway app exited")
	}
}
