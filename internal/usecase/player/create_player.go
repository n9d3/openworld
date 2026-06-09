package player

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	inventorydomain "github.com/n9d3/openworld/internal/domain/inventory"
	playerdomain "github.com/n9d3/openworld/internal/domain/player"
	jwtinfra "github.com/n9d3/openworld/internal/infrastructure/security/jwt"
)

type CreatePlayerUsecase struct {
	PlayerRepo    playerdomain.Repository
	InventoryRepo inventorydomain.Repository
	JWT           *jwtinfra.Service
}

type CreatePlayerInput struct {
	AccountID string
	Name      string
}

type CreatePlayerOutput struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Level       int      `json:"level"`
	HP          int      `json:"hp"`
	Stamina     int      `json:"stamina"`
	MapID       string   `json:"mapId"`
	Position    Position `json:"position"`
	AccessToken string   `json:"accessToken"`
}

func NewCreatePlayerUsecase(
	playerRepo playerdomain.Repository,
	inventoryRepo inventorydomain.Repository,
	jwtSvc *jwtinfra.Service,
) *CreatePlayerUsecase {
	return &CreatePlayerUsecase{
		PlayerRepo:    playerRepo,
		InventoryRepo: inventoryRepo,
		JWT:           jwtSvc,
	}
}

func (u *CreatePlayerUsecase) Execute(ctx context.Context, in CreatePlayerInput) (*CreatePlayerOutput, error) {
	if err := playerdomain.ValidateName(in.Name); err != nil {
		return nil, err
	}

	_, err := u.PlayerRepo.GetByAccountID(ctx, in.AccountID)
	if err == nil {
		return nil, playerdomain.ErrPlayerAlreadyExists
	}
	if !errors.Is(err, playerdomain.ErrPlayerNotFound) {
		return nil, err
	}

	now := time.Now()

	p := &playerdomain.Player{
		ID:         uuid.NewString(),
		AccountID:  in.AccountID,
		Name:       in.Name,
		Level:      1,
		HP:         100,
		HPMax:      100,
		Stamina:    100,
		StaminaMax: 100,
		Hunger:     100,
		Thirst:     100,
		MapID:      "world_1",
		PosX:       0,
		PosY:       0,
		PosZ:       0,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	if err := u.PlayerRepo.Create(ctx, p); err != nil {
		return nil, err
	}

	for _, itemID := range []string{"axe", "pickaxe"} {
		_ = u.InventoryRepo.AddItem(ctx, p.ID, itemID, 1)
	}

	accessToken, err := u.JWT.Generate(p.AccountID, p.ID)
	if err != nil {
		return nil, err
	}

	return &CreatePlayerOutput{
		ID:          p.ID,
		Name:        p.Name,
		Level:       p.Level,
		HP:          p.HP,
		Stamina:     p.Stamina,
		MapID:       p.MapID,
		AccessToken: accessToken,
		Position: Position{
			X: p.PosX,
			Y: p.PosY,
			Z: p.PosZ,
		},
	}, nil
}
