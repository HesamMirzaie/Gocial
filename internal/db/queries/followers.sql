-- name: Follow :exec
INSERT INTO followers (user_id, follower_id) VALUES (sqlc.arg(actor_id), sqlc.arg(target_id));

-- name: Unfollow :exec
DELETE FROM followers WHERE user_id = sqlc.arg(actor_id) AND follower_id = sqlc.arg(target_id);
