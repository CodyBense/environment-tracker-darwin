-- name: CreateEnvironmental :one
INSERT INTO environmentals(id, created_at, temperature, humidity)
VALUES(
gen_random_uuid(),
NOW(),
$1,
$2
)
RETURNING *;

-- name: GetEnvironmentals :many
SELECT * FROM environmentals;
