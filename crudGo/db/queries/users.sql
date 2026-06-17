-- name: ListUsers :many
SELECT *
FROM users;

-- name: CreateUser :one
INSERT INTO users (name, email)
VALUES ($1, $2)
RETURNING *;

-- name: GetUserByID :one
SELECT *
FROM users
WHERE id = $1;


-- name: UpdateUser :one
UPDATE users
SET
    name=$1,
    email=$2
WHERE id=$3
RETURNING *;

-- name: DeleteUser :exec
DELETE FROM users
WHERE id=$1;


