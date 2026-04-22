CREATE TABLE accounts (
                          id UUID PRIMARY KEY,
                          platform VARCHAR(50) NOT NULL,
                          platform_user_id VARCHAR(100) NOT NULL,
                          created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                          updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                          UNIQUE(platform, platform_user_id)
);

CREATE TABLE players (
                         id UUID PRIMARY KEY,
                         account_id UUID NOT NULL REFERENCES accounts(id),
                         name VARCHAR(50) NOT NULL,
                         level INT NOT NULL DEFAULT 1,
                         hp INT NOT NULL DEFAULT 100,
                         hp_max INT NOT NULL DEFAULT 100,
                         stamina INT NOT NULL DEFAULT 100,
                         stamina_max INT NOT NULL DEFAULT 100,
                         hunger INT NOT NULL DEFAULT 100,
                         thirst INT NOT NULL DEFAULT 100,
                         map_id VARCHAR(50) NOT NULL DEFAULT 'world_1',
                         pos_x DOUBLE PRECISION NOT NULL DEFAULT 0,
                         pos_y DOUBLE PRECISION NOT NULL DEFAULT 0,
                         pos_z DOUBLE PRECISION NOT NULL DEFAULT 0,
                         last_login_at TIMESTAMPTZ,
                         created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                         updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                         UNIQUE(account_id)
);

CREATE TABLE player_sessions (
                                 id UUID PRIMARY KEY,
                                 player_id UUID REFERENCES players(id),
                                 account_id UUID NOT NULL REFERENCES accounts(id),
                                 refresh_token VARCHAR(255) NOT NULL UNIQUE,
                                 expired_at TIMESTAMPTZ NOT NULL,
                                 created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                                 updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_players_account_id ON players(account_id);
CREATE INDEX idx_player_sessions_account_id ON player_sessions(account_id);
CREATE INDEX idx_player_sessions_refresh_token ON player_sessions(refresh_token);