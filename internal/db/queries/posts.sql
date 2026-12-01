-- name: UserFeed :many
SELECT p.id, p.user_id, p.title, p.content, p.created_at, COALESCE(p.version, 0)::int AS version, p.tags,
 u.username, (SELECT count(*) FROM comments c WHERE c.post_id = p.id) AS comments_count
FROM posts p JOIN users u ON u.id = p.user_id
WHERE (p.user_id = sqlc.arg(viewer_id) OR EXISTS (
 SELECT 1 FROM followers f WHERE f.user_id = sqlc.arg(viewer_id) AND f.follower_id = p.user_id
))
AND (p.title ILIKE '%' || sqlc.arg(search)::text || '%' OR p.content ILIKE '%' || sqlc.arg(search)::text || '%')
AND (cardinality(sqlc.arg(tags)::varchar[]) = 0 OR p.tags @> sqlc.arg(tags)::varchar[])
AND (sqlc.narg(since)::timestamptz IS NULL OR p.created_at >= sqlc.narg(since)::timestamptz)
AND (sqlc.narg(until)::timestamptz IS NULL OR p.created_at <= sqlc.narg(until)::timestamptz)
ORDER BY CASE WHEN sqlc.arg(ascending)::boolean THEN p.created_at END ASC,
 CASE WHEN NOT sqlc.arg(ascending)::boolean THEN p.created_at END DESC,
 CASE WHEN sqlc.arg(ascending)::boolean THEN p.id END ASC, p.id DESC
LIMIT sqlc.arg(page_size)::bigint OFFSET sqlc.arg(page_offset)::bigint;

-- name: CreatePost :one
INSERT INTO posts (content, title, user_id, tags) VALUES ($1, $2, $3, $4)
RETURNING id, created_at, updated_at;

-- name: GetPost :one
SELECT id, user_id, title, content, created_at, updated_at, tags, COALESCE(version, 0)::int AS version
FROM posts WHERE id = $1;

-- name: DeletePost :execrows
DELETE FROM posts WHERE id = $1;

-- name: UpdatePost :one
UPDATE posts SET title = $1, content = $2, version = COALESCE(version, 0) + 1
WHERE id = $3 AND COALESCE(version, 0) = sqlc.arg(expected_version)::int
RETURNING version::int;
