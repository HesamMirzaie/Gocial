-- name: CreateInvitation :exec
INSERT INTO user_invitations (token, user_id, expiry) VALUES ($1, $2, $3);

-- name: ConsumeInvitation :one
DELETE FROM user_invitations WHERE token = $1 AND expiry > now() RETURNING user_id;

-- name: SetUserActive :execrows
UPDATE users SET is_active = true WHERE id = $1;

-- name: DeleteUserInvitations :exec
DELETE FROM user_invitations WHERE user_id = $1;
