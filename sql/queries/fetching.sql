-- name: MarkFeedFetched :exec
update feeds
set 
    last_fetched_at = $2, 
    updated_at = $2
where id = $1;

-- name: GetNextFeedToFetch :one
select * from feeds
order by updated_at nulls first
limit 1;