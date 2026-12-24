-- name: ListGameNames :many
SELECT id, name FROM games
WHERE user_id = $1;

-- name: ListImportedPlaythroughs :many
SELECT p.game_id, p.import_id::text AS import_id
FROM playthroughs p
JOIN games g ON g.id = p.game_id
WHERE g.user_id = $1 AND p.import_id IS NOT NULL;

-- name: CreateGames :many
INSERT INTO games (user_id, name)
SELECT sqlc.arg('user_id')::bigint, unnest(sqlc.arg('names')::text[])
    RETURNING id, name;

-- name: CreateDLCs :many
INSERT INTO games (user_id, parent_id, name)
SELECT sqlc.arg('user_id')::bigint,
       unnest(sqlc.arg('parent_ids')::bigint[]),
       unnest(sqlc.arg('names')::text[])
    RETURNING id, name;

-- name: ImportPlaythroughs :execrows
-- A score of 0 and an empty label mean no value.
INSERT INTO playthroughs (game_id, import_id, platform, status, ended_on, score, label)
SELECT r.game_id, r.import_id, r.platform, r.status, r.ended_on, NULLIF(r.score, 0), NULLIF(r.label, '')
FROM (
    SELECT unnest(sqlc.arg('game_ids')::bigint[]) AS game_id,
           unnest(sqlc.arg('import_ids')::text[]) AS import_id,
           unnest(sqlc.arg('platforms')::text[]) AS platform,
           unnest(sqlc.arg('statuses')::text[]) AS status,
           unnest(sqlc.arg('dates')::date[]) AS ended_on,
           unnest(sqlc.arg('scores')::smallint[]) AS score,
           unnest(sqlc.arg('labels')::text[]) AS label
) r;
