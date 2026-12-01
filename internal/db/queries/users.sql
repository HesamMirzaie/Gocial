-- name: CreateUser :one
INSERT INTO users (username, password, email, role_id)
VALUES ($1, $2, $3, (SELECT roles.id FROM roles WHERE name = sqlc.arg(role_name)))
RETURNING id, created_at;

-- name: ActiveUserByID :one
SELECT u.id, u.username, u.email, u.password, u.created_at,
 r.id AS role_id, r.name, r.level, r.description
FROM users u JOIN roles r ON r.id = u.role_id
WHERE u.id = $1 AND u.is_active;

-- name: ActiveUserByEmail :one
SELECT id, username, email, password, created_at FROM users WHERE email = $1 AND is_active;

-- name: DeleteUser :exec
DELETE FROM users WHERE id = $1;
