package session

import "time"

type Session struct {
	ID           string    `db:"id" json:"id"`
	AccountID    string    `db:"account_id" json:"accountId"`
	PlayerID     *string   `db:"player_id" json:"playerId,omitempty"`
	RefreshToken string    `db:"refresh_token" json:"refreshToken"`
	ExpiredAt    time.Time `db:"expired_at" json:"expiredAt"`
	CreatedAt    time.Time `db:"created_at" json:"createdAt"`
	UpdatedAt    time.Time `db:"updated_at" json:"updatedAt"`
}
