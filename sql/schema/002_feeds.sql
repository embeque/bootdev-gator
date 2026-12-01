-- +goose Up
Create table feeds(
    id integer primary key,
    created_at timestamp not null,
    updated_at timestamp not null,
    name text,
    url text unique,
    user_id uuid,
    foreign key (user_id) references users(id) on delete cascade
);

-- -goose Down
drop table feeds;