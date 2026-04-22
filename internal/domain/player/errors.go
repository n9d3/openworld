package player

import "errors"

var (
	ErrPlayerNotFound      = errors.New("player not found")
	ErrPlayerAlreadyExists = errors.New("player already exists")
	ErrInvalidPlayerName   = errors.New("invalid player name")
)
