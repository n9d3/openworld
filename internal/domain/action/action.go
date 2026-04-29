package action

import "time"

type Type string

const (
	TypeGather Type = "gather"
)

type Action struct {
	PlayerID   string
	Type       Type
	ResourceID string

	StartAt time.Time
	EndAt   time.Time
}
