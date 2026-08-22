-- name: AddRefreshToken :one
insert into refresh_tokens (token, created_at, updated_at, user_id, expires_at, revoked_at)
values (
    $1,
    NOW(),
    NOW(),
    $2,
    $3,
    $4
)
returning *;

-- name: LookupRefreshToken :one
select token, created_at, updated_at, user_id, expires_at, revoked_at
from refresh_tokens
where token = $1;

-- name: Revoke :exec
update refresh_tokens
set 
    revoked_at = NOW(),
    updated_at = NOW()
where token = $1;