package main

import (
	"fmt"
	"time"

	"github.com/n9d3/openworld/internal/app"
	"github.com/n9d3/openworld/internal/bootstrap"
	"github.com/n9d3/openworld/internal/delivery/http/handler"
	httpmiddleware "github.com/n9d3/openworld/internal/delivery/http/middleware"
	router "github.com/n9d3/openworld/internal/delivery/http/router"
	ws "github.com/n9d3/openworld/internal/delivery/websocket"
	worlddomain "github.com/n9d3/openworld/internal/domain/world"
	"github.com/n9d3/openworld/internal/infrastructure/persistence/sqlstore"
	jwtinfra "github.com/n9d3/openworld/internal/infrastructure/security/jwt"
	authuc "github.com/n9d3/openworld/internal/usecase/auth"
	playeruc "github.com/n9d3/openworld/internal/usecase/player"
)

func main() {
	ctx, cancel := bootstrap.SignalContext()
	defer cancel()

	res, err := bootstrap.NewResources(ctx, "server")
	if err != nil {
		panic(fmt.Errorf("new resources: %w", err))
	}
	defer func() {
		if err := res.Close(); err != nil {
			res.Logger.Error().Err(err).Msg("close resources failed")
		}
	}()

	server := bootstrap.NewHTTPServer()

	ttl, err := time.ParseDuration(res.Config.Auth.AccessTokenTTL)
	if err != nil {
		res.Logger.Fatal().Err(err).Msg("invalid auth access token ttl")
	}

	jwtSvc := jwtinfra.NewService(res.Config.Auth.AccessTokenSecret, ttl)

	accountRepo := &sqlstore.AccountRepo{DB: res.DB}
	playerRepo := &sqlstore.PlayerRepo{DB: res.DB}
	sessionRepo := &sqlstore.SessionRepo{DB: res.DB}

	hub := ws.NewHub()
	state := ws.NewStateStore()
	world := worlddomain.NewWorld()

	tickLoop := &ws.TickLoop{
		Logger:   res.Logger,
		State:    state,
		Hub:      hub,
		World:    world,
		TickRate: 50 * time.Millisecond,
		Speed:    5,
	}

	go tickLoop.Run(ctx)
	
	wsHandler := ws.NewHandler(res.Logger, hub, state, jwtSvc, playerRepo, world)

	saver := &ws.Saver{
		Logger: res.Logger,
		State:  state,
		UpdateFunc: func(playerID string, x, y, z float64) error {
			return playerRepo.UpdatePosition(ctx, playerID, x, y, z)
		},
	}
	go saver.Run(ctx)

	loginUC := authuc.NewLoginUsecase(accountRepo, playerRepo, sessionRepo, jwtSvc)
	createPlayerUC := playeruc.NewCreatePlayerUsecase(playerRepo, jwtSvc)
	getProfileUC := playeruc.NewGetProfileUsecase(playerRepo)

	authHandler := handler.NewAuthHandler(loginUC)
	playerHandler := handler.NewPlayerHandler(createPlayerUC, getProfileUC)

	router.RegisterRoutes(server, &router.Handlers{
		Auth:   authHandler,
		Player: playerHandler,
		WS:     wsHandler,
	}, &router.Middlewares{
		Auth: httpmiddleware.AuthMiddleware(jwtSvc),
	})

	serverApp := &app.ServerApp{
		Logger: res.Logger,
		HTTP:   server,
		Addr:   fmt.Sprintf(":%d", res.Config.API.Port),
	}

	if err := serverApp.Run(ctx); err != nil {
		res.Logger.Fatal().Err(err).Msg("server exited")
	}
}
