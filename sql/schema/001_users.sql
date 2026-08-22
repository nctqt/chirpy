-- +goose Up
CREATE TABLE users (
    id UUID primary key not null,
    created_at timestamp not null,
    updated_at timestamp not null,
    email text unique not null
); 

-- +goose Down
DROP TABLE users;
