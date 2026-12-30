-- +goose Up
-- A run can be of the demo, not of the full game. A demo is completed or dropped.
ALTER TABLE playthroughs ADD COLUMN is_demo BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE playthroughs ADD CONSTRAINT playthroughs_demo_status CHECK (NOT is_demo OR status IN ('completed', 'dropped'));

-- +goose Down
ALTER TABLE playthroughs DROP CONSTRAINT playthroughs_demo_status;
ALTER TABLE playthroughs DROP COLUMN is_demo;
