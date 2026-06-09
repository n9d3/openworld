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
	"github.com/n9d3/openworld/internal/infrastructure/config"
	"github.com/n9d3/openworld/internal/infrastructure/memory"
	"github.com/n9d3/openworld/internal/infrastructure/persistence/sqlstore"
	jwtinfra "github.com/n9d3/openworld/internal/infrastructure/security/jwt"
	"github.com/n9d3/openworld/internal/runtime"
	authuc "github.com/n9d3/openworld/internal/usecase/auth"
	"github.com/n9d3/openworld/internal/usecase/craft"
	gatheruc "github.com/n9d3/openworld/internal/usecase/gather"
	playeruc "github.com/n9d3/openworld/internal/usecase/player"
)

func main() {
	ctx, cancel := bootstrap.SignalContext()
	defer cancel()

	// 1. 基礎資源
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
	server.Static("/assets", "web/assets")

	// 2. Domain / runtime state
	world := worlddomain.NewWorld()
	hub := ws.NewHub()
	state := ws.NewStateStore()
	recipes, err := config.LoadRecipes("configs/recipes.yaml")
	if err != nil {
		res.Logger.Fatal().Err(err).Msg("load recipes failed")
	}

	// 3. Infrastructure repos
	accountRepo := &sqlstore.AccountRepo{DB: res.DB}
	playerRepo := &sqlstore.PlayerRepo{DB: res.DB}
	sessionRepo := &sqlstore.SessionRepo{DB: res.DB}
	inventoryRepo := &sqlstore.InventoryRepo{DB: res.DB}
	recipeRepo := config.NewRecipeConfigRepo(recipes)

	actionStore := memory.NewActionStore()

	// 4. Security services
	ttl, err := time.ParseDuration(res.Config.Auth.AccessTokenTTL)
	if err != nil {
		res.Logger.Fatal().Err(err).Msg("invalid auth access token ttl")
	}
	jwtSvc := jwtinfra.NewService(res.Config.Auth.AccessTokenSecret, ttl)

	// 5. Usecases
	loginUC := authuc.NewLoginUsecase(accountRepo, playerRepo, sessionRepo, jwtSvc)
	createPlayerUC := playeruc.NewCreatePlayerUsecase(playerRepo, inventoryRepo, jwtSvc)
	getProfileUC := playeruc.NewGetProfileUsecase(playerRepo)
	gatherUC := gatheruc.NewGatherUsecase(inventoryRepo, world, actionStore)
	craftUC := craft.NewCraftUsecase(inventoryRepo, recipeRepo)

	// 6. Realtime background loops
	tickLoop := &runtime.TickLoop{
		Logger:   res.Logger,
		State:    state,
		Hub:      hub,
		World:    world,
		TickRate: 50 * time.Millisecond,
		Speed:    5,
	}
	saver := &runtime.Saver{
		Logger: res.Logger,
		State:  state,
		UpdateFunc: func(playerID string, x, y, z float64) error {
			return playerRepo.UpdatePosition(ctx, playerID, x, y, z)
		},
	}

	resourceRespawnLoop := &runtime.ResourceRespawnLoop{
		Logger: res.Logger,
		World:  world,
		Hub:    hub,
	}

	gatherCompleteLoop := &runtime.GatherCompleteLoop{
		Logger:        res.Logger,
		ActionStore:   actionStore,
		InventoryRepo: inventoryRepo,
		World:         world,
		Hub:           hub,
		State:         state,
	}

	gameRuntime := &runtime.GameRuntime{
		TickLoop:        tickLoop,
		Saver:           saver,
		ResourceRespawn: resourceRespawnLoop,
		GatherComplete:  gatherCompleteLoop,
	}

	gameRuntime.Run(ctx)

	// 7. Handlers
	authHandler := handler.NewAuthHandler(loginUC)
	playerHandler := handler.NewPlayerHandler(createPlayerUC, getProfileUC)
	recipeHandler := handler.NewRecipeHandler(recipeRepo)
	wsHandler := ws.NewHandler(
		res.Logger,
		hub,
		state,
		actionStore,
		jwtSvc,
		playerRepo,
		inventoryRepo,
		gatherUC,
		craftUC,
		world,
	)

	// 8. Routes
	router.RegisterRoutes(server, &router.Handlers{
		Auth:   authHandler,
		Player: playerHandler,
		Recipe: recipeHandler,
		WS:     wsHandler,
	}, &router.Middlewares{
		Auth: httpmiddleware.AuthMiddleware(jwtSvc),
	})

	// 9. Run
	serverApp := &app.ServerApp{
		Logger: res.Logger,
		HTTP:   server,
		Addr:   fmt.Sprintf(":%d", res.Config.API.Port),
	}

	if err := serverApp.Run(ctx); err != nil {
		res.Logger.Fatal().Err(err).Msg("server exited")
	}
}
