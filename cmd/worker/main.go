package main

import (
	"fmt"

	"github.com/n9d3/openworld/internal/app"
	"github.com/n9d3/openworld/internal/bootstrap"
)

func main() {
	ctx, cancel := bootstrap.SignalContext()
	defer cancel()

	res, err := bootstrap.NewResources(ctx, "worker")
	if err != nil {
		panic(fmt.Errorf("new resources: %w", err))
	}
	defer func() {
		if err := res.Close(); err != nil {
			res.Logger.Error().Err(err).Msg("close resources failed")
		}
	}()

	workerApp := &app.WorkerApp{
		Logger: res.Logger,
		DB:     res.DB,
		Redis:  res.Redis,
		Config: res.Config,
	}

	if err := workerApp.Run(ctx); err != nil {
		res.Logger.Fatal().Err(err).Msg("worker app exited")
	}
}
