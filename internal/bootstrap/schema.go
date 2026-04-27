package bootstrap

import "github.com/jmoiron/sqlx"

func InitSchema(db *sqlx.DB) error {
	schema := `
CREATE TABLE IF NOT EXISTS accounts (
    id TEXT PRIMARY KEY,
    platform TEXT,
    platform_user_id TEXT,
    created_at DATETIME,
    updated_at DATETIME
);

CREATE TABLE IF NOT EXISTS players (
    id TEXT PRIMARY KEY,
    account_id TEXT,
    name TEXT,
    level INTEGER,
    hp INTEGER,
    hp_max INTEGER,
    stamina INTEGER,
    stamina_max INTEGER,
    hunger INTEGER,
    thirst INTEGER,
    map_id TEXT,
    pos_x REAL,
    pos_y REAL,
    pos_z REAL,
    last_login_at DATETIME,
    created_at DATETIME,
    updated_at DATETIME
);

CREATE TABLE IF NOT EXISTS player_sessions (
    id TEXT PRIMARY KEY,
    account_id TEXT,
    player_id TEXT,
    refresh_token TEXT,
    expired_at DATETIME,
    created_at DATETIME,
    updated_at DATETIME
);

CREATE TABLE IF NOT EXISTS inventories (
    id TEXT PRIMARY KEY,
    player_id TEXT NOT NULL,
    item_code TEXT NOT NULL,
    amount INTEGER NOT NULL,
    created_at DATETIME,
    updated_at DATETIME,
    UNIQUE(player_id, item_code)
);

`
	_, err := db.Exec(schema)
	return err
}
