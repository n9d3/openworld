package main

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/n9d3/openworld/internal/app"
	"github.com/n9d3/openworld/internal/bootstrap"
	router "github.com/n9d3/openworld/internal/delivery/http/router"
)

func main() {
	ctx, cancel := bootstrap.SignalContext()
	defer cancel()

	cfg, err := bootstrap.LoadConfig()
	if err != nil {
		panic(fmt.Errorf("load config: %w", err))
	}

	logger := bootstrap.NewLogger("api", cfg.Log)

	db, err := bootstrap.NewPostgres(ctx, cfg.Postgres)
	if err != nil {
		logger.Fatal().Err(err).Msg("init postgres failed")
	}
	defer func() {
		if err := db.Close(); err != nil {
			logger.Error().Err(err).Msg("close postgres failed")
		}
	}()

	rdb, err := bootstrap.NewRedis(cfg.Redis)
	if err != nil {
		logger.Fatal().Err(err).Msg("init redis failed")
	}
	defer func() {
		if err := rdb.Close(); err != nil {
			logger.Error().Err(err).Msg("close redis failed")
		}
	}()

	server := bootstrap.NewHTTPServer()

	apiApp := &app.APIApp{
		Logger: logger,
		Server: server,
		Addr:   fmt.Sprintf(":%d", cfg.API.Port),
	}

	// 👇 在這裡接上 router
	router.RegisterRoutes(server)

	if err := apiApp.Run(ctx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Fatal().Err(err).Msg("api app exited")
	}
}
