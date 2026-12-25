-- +goose Up
-- Scores have one decimal. The old whole scores stay the same: 9 is now 9.0.
ALTER TABLE playthroughs ALTER COLUMN score TYPE DOUBLE PRECISION;

-- +goose Down
ALTER TABLE playthroughs ALTER COLUMN score TYPE SMALLINT USING ROUND(score)::smallint;
