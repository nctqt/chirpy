-- +goose Up
CREATE TABLE chirps (
    id UUID primary key not null,
    created_at timestamp not null,
    updated_at timestamp not null,
    body text not null,
    user_id UUID not null references users(id) on delete cascade
); 

-- +goose Down
DROP TABLE chirps;
