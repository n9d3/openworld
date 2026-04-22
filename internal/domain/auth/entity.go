package auth

import "time"

type Account struct {
	ID             string
	Platform       string
	PlatformUserID string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
