-- name: CreateUser :one
insert into users (id, created_at, updated_at, email, hashed_password)
values (
    gen_random_uuid(),
    NOW(),
    NOW(),
    $1,
    $2
)
returning *;

-- name: DeleteUsers :exec
truncate table users cascade;

-- name: GetUserByEmail :one
select id, created_at, updated_at, email, hashed_password, is_chirpy_red
from users
where email = $1;

-- name: UpdateUser :one
update users
set 
    email = $2,
    hashed_password = $3,
    updated_at = NOW()
where id = $1
returning *;

-- name: UpgradeUser :one
update users
set 
    is_chirpy_red = true,
    updated_at = NOW()
where id = $1
returning *;
