package bootstrap

//import (
//	httpdelivery "github.com/n9d3/openworld/internal/delivery/http/handler"
//	playerrepo "github.com/n9d3/openworld/internal/infrastructure/persistence/postgres"
//	playeruc "github.com/n9d3/openworld/internal/usecase/player"
//)
//
//type Modules struct {
//	Player *PlayerModule
//}
//
//type PlayerModule struct {
//	Handler *httpdelivery.PlayerHandler
//}
//
//func BuildModules(res *Resources) *Modules {
//	// repo
//	playerRepo := &playerrepo.PlayerRepo{
//		DB: res.DB,
//	}
//
//	// usecase
//	createPlayerUC := &playeruc.CreatePlayerUsecase{
//		PlayerRepo: playerRepo,
//	}
//
//	getProfileUC := &playeruc.GetProfileUsecase{
//		PlayerRepo: playerRepo,
//	}
//
//	// handler
//	playerHandler := &httpdelivery.PlayerHandler{
//		CreatePlayer: createPlayerUC,
//		GetProfile:   getProfileUC,
//	}
//
//	return &Modules{
//		Player: &PlayerModule{
//			Handler: playerHandler,
//		},
//	}
//}
