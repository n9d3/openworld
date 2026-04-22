package player

import "time"

type Player struct {
	ID          string
	AccountID   string
	Name        string
	Level       int
	HP          int
	HPMax       int
	Stamina     int
	StaminaMax  int
	Hunger      int
	Thirst      int
	MapID       string
	PosX        float64
	PosY        float64
	PosZ        float64
	LastLoginAt *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
