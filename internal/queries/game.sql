-- name: ListGameNames :many
SELECT id, name FROM games
WHERE user_id = $1;

-- name: ListGames :many
SELECT id, name, parent_id FROM games
WHERE user_id = $1
ORDER BY LOWER(name);

-- name: CreateGame :one
INSERT INTO games (user_id, parent_id, name)
VALUES ($1, $2, $3)
    RETURNING id;

-- name: UpdateGame :exec
UPDATE games SET name = $3, parent_id = $4, updated_at = NOW()
WHERE id = $1 AND user_id = $2;

-- name: DeleteGame :execrows
DELETE FROM games
WHERE id = $1 AND user_id = $2;

-- name: DeleteGameDetails :exec
DELETE FROM game_details
WHERE game_id = ANY(sqlc.arg('game_ids')::bigint[]);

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
           unnest(sqlc.arg('scores')::double precision[]) AS score,
           unnest(sqlc.arg('labels')::text[]) AS label
) r;

-- name: CreatePlaythrough :execrows
INSERT INTO playthroughs (game_id, platform, status, ended_on, score, label, is_demo)
SELECT g.id, sqlc.arg('platform'), sqlc.arg('status'), sqlc.arg('ended_on'), sqlc.narg('score'), sqlc.narg('label'),
       sqlc.arg('is_demo')
FROM games g
WHERE g.id = sqlc.arg('game_id') AND g.user_id = sqlc.arg('user_id');

-- name: GetPlaythroughGame :one
SELECT p.game_id FROM playthroughs p
JOIN games g ON g.id = p.game_id
WHERE p.id = $1 AND g.user_id = $2;

-- name: UpdatePlaythrough :execrows
UPDATE playthroughs p
SET platform = sqlc.arg('platform'), status = sqlc.arg('status'), ended_on = sqlc.arg('ended_on'),
    score = sqlc.narg('score'), label = sqlc.narg('label'), is_demo = sqlc.arg('is_demo'), updated_at = NOW()
FROM games g
WHERE p.id = sqlc.arg('id') AND g.id = p.game_id AND g.user_id = sqlc.arg('user_id');

-- name: DeletePlaythrough :execrows
DELETE FROM playthroughs p
USING games g
WHERE p.id = sqlc.arg('id') AND g.id = p.game_id AND g.user_id = sqlc.arg('user_id');

-- name: ListPlaythroughs :many
SELECT p.id, p.game_id, g.name, parent.name AS parent_name, p.platform, p.status, p.ended_on, p.score, p.label,
       p.is_demo, d.cover_id
FROM playthroughs p
JOIN games g ON g.id = p.game_id
LEFT JOIN games parent ON parent.id = g.parent_id
LEFT JOIN game_details d ON d.game_id = g.id
WHERE g.user_id = $1
ORDER BY p.ended_on DESC, p.id DESC;

-- name: CountPlaythroughs :many
-- One row for each mix of year, type, status and score.
SELECT EXTRACT(YEAR FROM p.ended_on)::int AS year,
       (g.parent_id IS NOT NULL)::bool AS is_dlc,
       p.is_demo,
       p.status,
       p.score,
       COUNT(*)::int AS total
FROM playthroughs p
JOIN games g ON g.id = p.game_id
WHERE g.user_id = $1
GROUP BY 1, 2, 3, 4, 5
ORDER BY 1;

-- name: GetGame :one
SELECT g.id, g.name, g.parent_id, parent.name AS parent_name,
       d.url, d.cover_id, d.summary, d.released_on,
       d.critic_score, COALESCE(d.critic_count, 0)::int AS critic_count,
       d.user_score, COALESCE(d.user_count, 0)::int AS user_count
FROM games g
LEFT JOIN games parent ON parent.id = g.parent_id
LEFT JOIN game_details d ON d.game_id = g.id
WHERE g.id = $1 AND g.user_id = $2;

-- name: ListGameRuns :many
SELECT id, platform, status, ended_on, score, label, is_demo
FROM playthroughs
WHERE game_id = $1
ORDER BY ended_on, id;

-- name: ListGameDLCs :many
SELECT id, name FROM games
WHERE parent_id = $1
ORDER BY name;

-- name: ListGamesToSync :many
SELECT g.id, g.name, (g.parent_id IS NOT NULL)::bool AS is_dlc, d.igdb_id,
       COALESCE((SELECT MIN(p.ended_on) FROM playthroughs p WHERE p.game_id = g.id), CURRENT_DATE)::date AS first_played
FROM games g
LEFT JOIN game_details d ON d.game_id = g.id
WHERE g.id > sqlc.arg('after_id') AND (d.game_id IS NULL OR d.synced_at < NOW() - INTERVAL '1 day')
ORDER BY g.id
LIMIT sqlc.arg('batch_size');

-- name: SaveGameDetails :exec
-- A 0 and an empty text mean no value. A game that is gone by now adds nothing.
INSERT INTO game_details (
    game_id, igdb_id, url, cover_id, summary, released_on, critic_score, critic_count, user_score, user_count, synced_at
)
SELECT g.id, NULLIF(sqlc.arg('igdb_id')::bigint, 0), NULLIF(sqlc.arg('url')::text, ''),
       NULLIF(sqlc.arg('cover_id')::text, ''), NULLIF(sqlc.arg('summary')::text, ''), sqlc.narg('released_on')::date,
       NULLIF(sqlc.arg('critic_score')::double precision, 0), sqlc.arg('critic_count')::int,
       NULLIF(sqlc.arg('user_score')::double precision, 0), sqlc.arg('user_count')::int, NOW()
FROM games g
WHERE g.id = sqlc.arg('game_id')
ON CONFLICT (game_id) DO UPDATE SET
    igdb_id = EXCLUDED.igdb_id,
    url = EXCLUDED.url,
    cover_id = EXCLUDED.cover_id,
    summary = EXCLUDED.summary,
    released_on = EXCLUDED.released_on,
    critic_score = EXCLUDED.critic_score,
    critic_count = EXCLUDED.critic_count,
    user_score = EXCLUDED.user_score,
    user_count = EXCLUDED.user_count,
    synced_at = EXCLUDED.synced_at;
