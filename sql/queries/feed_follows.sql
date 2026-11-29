-- name: CreateFeedFollow :one
WITH inserted_feed_follow AS (
    INSERT INTO feed_follows (id, created_at, updated_at, user_id, feed_id)
    VALUES ($1, $2, $3, $4, $5)
    RETURNING *
)

SELECT ff.*, u.name AS user_name, f.name AS feed_name FROM inserted_feed_follow ff
JOIN users u ON ff.user_id=u.id
JOIN feeds f ON ff.feed_id=f.id
WHERE u.id=$4 AND f.id=$5;

-- name: GetFeedFollowsForUser :many
SELECT ff.*, u.name AS user_name, f.name AS feed_name FROM feed_follows ff
JOIN users u ON ff.user_id=u.id
JOIN feeds f ON ff.feed_id=f.id
WHERE u.id=$1;

-- name: DeleteFeedFollow :one
DELETE FROM feed_follows
WHERE user_id=$1 AND feed_id=$2
RETURNING *;