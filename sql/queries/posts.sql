-- name: CreatePost :one
INSERT INTO posts (created_at, updated_at, title, url, description, published_at, feed_id)
VALUES ($1, $1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetPostsForUser :many
select 
    posts.*,
    feed_follows.user_id
from posts
inner join feed_follows on feed_follows.feed_id = posts.feed_id
where feed_follows.user_id = $1
order by published_at desc 
limit $2;