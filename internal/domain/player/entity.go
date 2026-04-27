package player

import "time"

type Player struct {
	ID          string     `db:"id" json:"id"`
	AccountID   string     `db:"account_id" json:"accountId"`
	Name        string     `db:"name" json:"name"`
	Level       int        `db:"level" json:"level"`
	HP          int        `db:"hp" json:"hp"`
	HPMax       int        `db:"hp_max" json:"hpMax"`
	Stamina     int        `db:"stamina" json:"stamina"`
	StaminaMax  int        `db:"stamina_max" json:"staminaMax"`
	Hunger      int        `db:"hunger" json:"hunger"`
	Thirst      int        `db:"thirst" json:"thirst"`
	MapID       string     `db:"map_id" json:"mapId"`
	PosX        float64    `db:"pos_x" json:"posX"`
	PosY        float64    `db:"pos_y" json:"posY"`
	PosZ        float64    `db:"pos_z" json:"posZ"`
	LastLoginAt *time.Time `db:"last_login_at" json:"lastLoginAt,omitempty"`
	CreatedAt   time.Time  `db:"created_at" json:"createdAt"`
	UpdatedAt   time.Time  `db:"updated_at" json:"updatedAt"`
}
