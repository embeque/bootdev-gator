-- name: CreateFeedFollow :many
with inserted_feed_follow as (
    insert into feed_follows (user_id, feed_id, created_at, updated_at)
    values ($1, $2, $3, $4)
    returning *
)
select 
    inserted_feed_follow.*,
    feeds.name as feed_name,
    users.name as user_name
from inserted_feed_follow
inner join users on users.id = inserted_feed_follow.user_id
inner join feeds on feeds.id = inserted_feed_follow.feed_id;

-- name: GetFeedFollowsForUser :many
select 
    feed_follows.*, 
    feeds.name as feed_name,
    users.name as user_name
from feed_follows
inner join users on feed_follows.user_id = users.id
inner join feeds on feed_follows.feed_id = feeds.id
where feed_follows.user_id = $1;

-- name: DeleteFollow :exec
delete from feed_follows
where user_id = $1 and feed_id = $2;