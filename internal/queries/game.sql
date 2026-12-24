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

-- name: ListPlaythroughs :many
SELECT p.id, p.game_id, g.name, parent.name AS parent_name, p.platform, p.status, p.ended_on, p.score, p.label
FROM playthroughs p
JOIN games g ON g.id = p.game_id
LEFT JOIN games parent ON parent.id = g.parent_id
WHERE g.user_id = $1
ORDER BY p.ended_on DESC, p.id DESC;

-- name: CountPlaythroughs :many
-- One row for each mix of year, type, status and score.
SELECT EXTRACT(YEAR FROM p.ended_on)::int AS year,
       (g.parent_id IS NOT NULL)::bool AS is_dlc,
       p.status,
       p.score,
       COUNT(*)::int AS total
FROM playthroughs p
JOIN games g ON g.id = p.game_id
WHERE g.user_id = $1
GROUP BY 1, 2, 3, 4
ORDER BY 1;
