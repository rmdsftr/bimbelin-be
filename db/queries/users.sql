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
