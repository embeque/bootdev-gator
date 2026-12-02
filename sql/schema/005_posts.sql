-- +goose Up
create table posts (
    id bigserial primary key,
    created_at timestamp not null,
    updated_at timestamp not null,
    title text not null,
    url text unique not null,
    description text not null,
    published_at timestamp,
    feed_id bigserial not null,
    foreign key (feed_id) references feeds(id) on delete cascade
);

-- +goose Down
drop table posts;