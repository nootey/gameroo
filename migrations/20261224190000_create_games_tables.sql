-- +goose Up
-- A DLC is a row with a parent: the game it belongs to.
CREATE TABLE games (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id),
    parent_id BIGINT REFERENCES games(id),
    name VARCHAR(255) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_games_user_id_name ON games(user_id, LOWER(name));
CREATE INDEX idx_games_parent_id ON games(parent_id);

CREATE TABLE playthroughs (
    id BIGSERIAL PRIMARY KEY,
    game_id BIGINT NOT NULL REFERENCES games(id) ON DELETE CASCADE,
    platform VARCHAR(20) NOT NULL,
    status VARCHAR(20) NOT NULL,
    ended_on DATE NOT NULL,
    score SMALLINT CHECK (score BETWEEN 1 AND 10),
    label VARCHAR(100),
    import_id VARCHAR(40),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_playthroughs_game_id_ended_on ON playthroughs(game_id, ended_on DESC, id DESC);
CREATE UNIQUE INDEX idx_playthroughs_import_id ON playthroughs(game_id, import_id) WHERE import_id IS NOT NULL;

-- +goose Down
DROP TABLE IF EXISTS playthroughs;
DROP TABLE IF EXISTS games;
