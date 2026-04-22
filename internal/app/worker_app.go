package app

import (
	"context"
	"sync"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"

	"github.com/n9d3/openworld/internal/bootstrap"
)

type WorkerApp struct {
	Logger zerolog.Logger
	DB     *sqlx.DB
	Redis  *redis.Client
	Config *bootstrap.Config

	jobs []Job
}

type Job struct {
	Name     string
	Interval time.Duration
	Handler  func(ctx context.Context) error
}

func (a *WorkerApp) Run(ctx context.Context) error {
	a.Logger.Info().Msg("worker app started")

	// 初始化 jobs
	a.jobs = a.buildJobs()

	var wg sync.WaitGroup

	for _, job := range a.jobs {
		wg.Add(1)
		go a.runJob(ctx, &wg, job)
	}

	<-ctx.Done()

	a.Logger.Info().Msg("worker shutting down...")

	wg.Wait()

	a.Logger.Info().Msg("worker stopped")

	return nil
}

func (a *WorkerApp) runJob(ctx context.Context, wg *sync.WaitGroup, job Job) {
	defer wg.Done()

	ticker := time.NewTicker(job.Interval)
	defer ticker.Stop()

	a.Logger.Info().
		Str("job", job.Name).
		Dur("interval", job.Interval).
		Msg("job started")

	for {
		select {
		case <-ctx.Done():
			a.Logger.Info().
				Str("job", job.Name).
				Msg("job stopped")
			return

		case <-ticker.C:
			start := time.Now()

			if err := job.Handler(ctx); err != nil {
				a.Logger.Error().
					Err(err).
					Str("job", job.Name).
					Msg("job failed")
			} else {
				a.Logger.Debug().
					Str("job", job.Name).
					Dur("duration", time.Since(start)).
					Msg("job done")
			}
		}
	}
}

func (a *WorkerApp) buildJobs() []Job {
	return []Job{
		{
			Name:     "heartbeat",
			Interval: 30 * time.Second,
			Handler:  a.heartbeatJob,
		},
		{
			Name:     "resource_respawn",
			Interval: 1 * time.Minute,
			Handler:  a.resourceRespawnJob,
		},
		{
			Name:     "session_cleanup",
			Interval: 2 * time.Minute,
			Handler:  a.sessionCleanupJob,
		},
	}
}

func (a *WorkerApp) heartbeatJob(ctx context.Context) error {
	a.Logger.Debug().Msg("worker heartbeat")
	return nil
}

func (a *WorkerApp) resourceRespawnJob(ctx context.Context) error {
	a.Logger.Info().Msg("running resource respawn job")

	// TODO:
	// 1. 查 world_resources respawn_at <= now
	// 2. 更新 state = active
	// 3. reset respawn_at

	return nil
}

func (a *WorkerApp) sessionCleanupJob(ctx context.Context) error {
	a.Logger.Info().Msg("running session cleanup job")

	// TODO:
	// 清掉過期 session / stale connections

	return nil
}
