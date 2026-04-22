package session

import "time"

type Session struct {
	ID           string
	AccountID    string
	PlayerID     *string
	RefreshToken string
	ExpiredAt    time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
