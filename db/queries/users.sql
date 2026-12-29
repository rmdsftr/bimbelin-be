-- name: GetUserPayload :one
SELECT id AS user_id, web_session_id, role, is_active FROM users WHERE id=$1;

-- name: GetUserProfile :one
SELECT id, nama, nickname, email, role, foto, no_hp, nama_bank, no_rekening,
       (password IS NOT NULL)::boolean AS punya_password,
       last_login_at, created_at
FROM users WHERE id = $1;

-- name: GetDetailUser :one
SELECT id, nama, nickname, email, role, foto, no_hp, nama_bank, no_rekening, is_active,
       (password IS NOT NULL)::boolean AS punya_password,
       (google_id IS NOT NULL)::boolean AS google_terhubung,
       last_login_at, created_at, updated_at
FROM users WHERE id = $1;

-- name: GetUserIdentityByEmail :one
SELECT id, nama, nickname, email, password AS password_hash, google_id, role, is_active FROM users WHERE LOWER(email) = LOWER(@email);

-- name: SetWebSession :exec
UPDATE users SET web_session_id = @web_session_id, last_login_at = now() WHERE id = @id;

-- name: ClearWebSession :exec
UPDATE users SET web_session_id = NULL WHERE id = @id AND web_session_id = @web_session_id;

-- name: GetUserIdentityByGoogleID :one
SELECT id, nama, nickname, email, password AS password_hash, google_id, role, is_active FROM users WHERE google_id = @google_id;

-- name: GetUserIdentityByID :one
SELECT id, nama, nickname, email, password AS password_hash, google_id, role, is_active FROM users WHERE id = $1;

-- name: GantiPassword :execrows
UPDATE users SET
    password = @password_baru::varchar,
    web_session_id = NULL
WHERE id = @id::uuid
  AND web_session_id = @sesi::varchar
  AND password IS NOT DISTINCT FROM sqlc.narg(password_lama)::varchar;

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
INSERT INTO users (id, nama, nickname, email, role, no_hp, nama_bank, no_rekening)
VALUES (@id, @nama, @nickname, @email, @role, sqlc.narg(no_hp), sqlc.narg(nama_bank), sqlc.narg(no_rekening))
RETURNING id, nama, email, role, foto, is_active;

-- name: CreateFirstOwner :execrows
INSERT INTO users (id, nama, nickname, email, password, role)
SELECT @id::uuid, @nama::varchar, @nickname::varchar, @email::varchar, @password::varchar, 'owner'::role_enum
WHERE NOT EXISTS (SELECT 1 FROM users WHERE role = 'owner');

-- name: LockStatusUser :one
SELECT is_active FROM users WHERE id = $1 FOR NO KEY UPDATE;

-- name: PertemuanTerjadwalTutor :one
SELECT m.nama_mapel, p.tanggal
FROM pertemuan_tutor pt
JOIN pertemuan p ON p.id = pt.pertemuan_id
JOIN mapel m ON m.id = p.mapel_id
WHERE pt.tutor_id = $1 AND p.status = 'terjadwal'
ORDER BY p.tanggal, p.jam_mulai, p.id
LIMIT 1;

-- name: UbahStatusUser :exec
UPDATE users SET
    is_active = @is_active::boolean,
    web_session_id = CASE WHEN @is_active::boolean THEN web_session_id ELSE NULL END
WHERE id = @id::uuid;

-- name: UbahRoleUser :exec
UPDATE users SET role = @role::role_enum, web_session_id = NULL
WHERE id = @id::uuid AND role <> @role::role_enum;

-- name: UbahDataUser :execrows
UPDATE users SET
    nama = CASE WHEN @set_nama::boolean THEN @nama::varchar ELSE nama END,
    nickname = CASE WHEN @set_nickname::boolean THEN @nickname::varchar ELSE nickname END,
    no_hp = CASE WHEN @set_no_hp::boolean THEN sqlc.narg(no_hp)::varchar ELSE no_hp END,
    nama_bank = CASE WHEN @set_nama_bank::boolean THEN sqlc.narg(nama_bank)::varchar ELSE nama_bank END,
    no_rekening = CASE WHEN @set_no_rekening::boolean THEN sqlc.narg(no_rekening)::varchar ELSE no_rekening END
WHERE id = @id::uuid;

-- name: LockFotoUser :one
SELECT foto FROM users WHERE id = $1 FOR NO KEY UPDATE;

-- name: UbahFotoUser :exec
UPDATE users SET foto = sqlc.narg(foto)::varchar WHERE id = @id::uuid;

-- name: DeleteUser :one
DELETE FROM users WHERE id = $1 RETURNING foto;

-- name: RingkasanUsers :one
SELECT
    COUNT(*) AS total_akun,
    COUNT(*) FILTER (WHERE role = 'tutor') AS total_tutor,
    COUNT(*) FILTER (WHERE is_active) AS total_akun_aktif
FROM users;
