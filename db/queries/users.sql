-- name: GetUserPayload :one
SELECT id AS user_id, web_session_id, role, is_active FROM users WHERE id=$1;

-- name: GetUserProfile :one
SELECT id, nama, email, role, foto FROM users WHERE id = $1;

-- name: GetUserIdentityByEmail :one
SELECT id, nama, password AS password_hash, google_id, role, is_active FROM users WHERE LOWER(email) = LOWER(@email);

-- name: SetWebSession :exec
UPDATE users SET web_session_id = @web_session_id, last_login_at = now() WHERE id = @id;

-- name: ClearWebSession :exec
UPDATE users SET web_session_id = NULL WHERE id = @id AND web_session_id = @web_session_id;

-- name: GetUserIdentityByGoogleID :one
SELECT id, nama, password AS password_hash, google_id, role, is_active FROM users WHERE google_id = @google_id;

-- name: LinkGoogleID :execrows
UPDATE users SET google_id = @google_id WHERE id = @id AND google_id IS NULL;

-- name: ListUsers :many
SELECT id, nama, email, role, foto, is_active
FROM users
WHERE (
  sqlc.narg(q)::text IS NULL
  OR nama  ILIKE '%' || sqlc.narg(q)::text || '%'
  OR email ILIKE '%' || sqlc.narg(q)::text || '%'
)
AND (sqlc.narg(role)::role_enum IS NULL OR role = sqlc.narg(role)::role_enum)
AND (sqlc.narg(is_active)::boolean IS NULL OR is_active = sqlc.narg(is_active)::boolean)
ORDER BY role, nama, id
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: CountUsers :one
SELECT count(*)
FROM users
WHERE (
  sqlc.narg(q)::text IS NULL
  OR nama  ILIKE '%' || sqlc.narg(q)::text || '%'
  OR email ILIKE '%' || sqlc.narg(q)::text || '%'
)
AND (sqlc.narg(role)::role_enum IS NULL OR role = sqlc.narg(role)::role_enum)
AND (sqlc.narg(is_active)::boolean IS NULL OR is_active = sqlc.narg(is_active)::boolean);

-- name: CreateUser :one
INSERT INTO users (id, nama, email, role, no_hp, nama_bank, no_rekening)
VALUES (@id, @nama, @email, @role, sqlc.narg(no_hp), sqlc.narg(nama_bank), sqlc.narg(no_rekening))
RETURNING id, nama, email, role, foto, is_active;

-- name: RingkasanUsers :one
SELECT
    COUNT(*) AS total_akun,
    COUNT(*) FILTER (WHERE role = 'tutor') AS total_tutor,
    COUNT(*) FILTER (WHERE is_active) AS total_akun_aktif
FROM users;
