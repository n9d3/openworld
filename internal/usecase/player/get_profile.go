package player

import (
	"context"

	playerdomain "github.com/n9d3/openworld/internal/domain/player"
)

type GetProfileUsecase struct {
	PlayerRepo playerdomain.Repository
}

type GetProfileInput struct {
	PlayerID string
}

type GetProfileOutput struct {
	ID         string   `json:"id"`
	AccountID  string   `json:"accountId"`
	Name       string   `json:"name"`
	Level      int      `json:"level"`
	HP         int      `json:"hp"`
	HPMax      int      `json:"hpMax"`
	Stamina    int      `json:"stamina"`
	StaminaMax int      `json:"staminaMax"`
	Hunger     int      `json:"hunger"`
	Thirst     int      `json:"thirst"`
	MapID      string   `json:"mapId"`
	Position   Position `json:"position"`
}

type Position struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	Z float64 `json:"z"`
}

func NewGetProfileUsecase(playerRepo playerdomain.Repository) *GetProfileUsecase {
	return &GetProfileUsecase{
		PlayerRepo: playerRepo,
	}
}

func (u *GetProfileUsecase) Execute(ctx context.Context, in GetProfileInput) (*GetProfileOutput, error) {
	p, err := u.PlayerRepo.GetByID(ctx, in.PlayerID)
	if err != nil {
		return nil, err
	}

	return &GetProfileOutput{
		ID:         p.ID,
		AccountID:  p.AccountID,
		Name:       p.Name,
		Level:      p.Level,
		HP:         p.HP,
		HPMax:      p.HPMax,
		Stamina:    p.Stamina,
		StaminaMax: p.StaminaMax,
		Hunger:     p.Hunger,
		Thirst:     p.Thirst,
		MapID:      p.MapID,
		Position: Position{
			X: p.PosX,
			Y: p.PosY,
			Z: p.PosZ,
		},
	}, nil
}
