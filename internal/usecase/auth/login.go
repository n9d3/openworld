package auth

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	authdomain "github.com/n9d3/openworld/internal/domain/auth"
	playerdomain "github.com/n9d3/openworld/internal/domain/player"
	sessiondomain "github.com/n9d3/openworld/internal/domain/session"
	jwtinfra "github.com/n9d3/openworld/internal/infrastructure/security/jwt"
)

type LoginUsecase struct {
	AccountRepo authdomain.AccountRepository
	PlayerRepo  playerdomain.Repository
	SessionRepo sessiondomain.Repository
	JWT         *jwtinfra.Service
}

type LoginInput struct {
	Platform       string
	PlatformUserID string
}

type LoginOutput struct {
	AccountID    string `json:"accountId"`
	PlayerID     string `json:"playerId,omitempty"`
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	HasPlayer    bool   `json:"hasPlayer"`
}

func NewLoginUsecase(
	accountRepo authdomain.AccountRepository,
	playerRepo playerdomain.Repository,
	sessionRepo sessiondomain.Repository,
	jwtSvc *jwtinfra.Service,
) *LoginUsecase {
	return &LoginUsecase{
		AccountRepo: accountRepo,
		PlayerRepo:  playerRepo,
		SessionRepo: sessionRepo,
		JWT:         jwtSvc,
	}
}

func (u *LoginUsecase) Execute(ctx context.Context, in LoginInput) (*LoginOutput, error) {
	acc, err := u.AccountRepo.GetByPlatformUserID(ctx, in.Platform, in.PlatformUserID)
	if err != nil {
		if !errors.Is(err, authdomain.ErrAccountNotFound) {
			return nil, err
		}

		now := time.Now()
		acc = &authdomain.Account{
			ID:             uuid.NewString(),
			Platform:       in.Platform,
			PlatformUserID: in.PlatformUserID,
			CreatedAt:      now,
			UpdatedAt:      now,
		}

		if err := u.AccountRepo.Create(ctx, acc); err != nil {
			return nil, err
		}
	}

	var playerID string
	hasPlayer := false

	p, err := u.PlayerRepo.GetByAccountID(ctx, acc.ID)
	if err == nil {
		playerID = p.ID
		hasPlayer = true
	} else if !errors.Is(err, playerdomain.ErrPlayerNotFound) {
		return nil, err
	}

	accessToken, err := u.JWT.Generate(acc.ID, playerID)
	if err != nil {
		return nil, err
	}

	refreshToken := uuid.NewString()
	now := time.Now()

	sess := &sessiondomain.Session{
		ID:           uuid.NewString(),
		AccountID:    acc.ID,
		RefreshToken: refreshToken,
		ExpiredAt:    now.Add(30 * 24 * time.Hour),
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if playerID != "" {
		sess.PlayerID = &playerID
	}

	if err := u.SessionRepo.Create(ctx, sess); err != nil {
		return nil, err
	}

	return &LoginOutput{
		AccountID:    acc.ID,
		PlayerID:     playerID,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		HasPlayer:    hasPlayer,
	}, nil
}
