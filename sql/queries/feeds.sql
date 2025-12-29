-- name: CreateFeed :one
INSERT INTO feeds (id, created_at, updated_at, name, url, user_id)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6
)
RETURNING *;

-- name: GetFeeds :many
SELECT feeds.name, feeds.url, users.name FROM feeds
INNER JOIN users
ON users.id = feeds.user_id;

-- name: FeedsByURL :one
SELECT * FROM feeds
WHERE url = $1;