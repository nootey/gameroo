-- +goose Up
-- What IGDB knows about a game. A row with no igdb_id means that IGDB has no match.
CREATE TABLE game_details (
    game_id BIGINT PRIMARY KEY REFERENCES games(id) ON DELETE CASCADE,
    igdb_id BIGINT,
    url VARCHAR(500),
    cover_id VARCHAR(100),
    summary TEXT,
    released_on DATE,
    critic_score DOUBLE PRECISION,
    critic_count INT NOT NULL DEFAULT 0,
    user_score DOUBLE PRECISION,
    user_count INT NOT NULL DEFAULT 0,
    synced_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_game_details_synced_at ON game_details(synced_at);

-- +goose Down
DROP TABLE IF EXISTS game_details;
