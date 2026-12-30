-- name: CreateLogAktivitas :exec
INSERT INTO log_aktivitas (id, user_id, aktivitas)
VALUES (@id, @user_id::uuid, @aktivitas);

-- name: ListLogAktivitas :many
SELECT l.id, l.user_id, u.nama, l.aktivitas, l.created_at
FROM log_aktivitas l
LEFT JOIN users u ON u.id = l.user_id
WHERE (sqlc.narg(dari)::timestamptz IS NULL OR l.created_at >= sqlc.narg(dari)::timestamptz)
  AND (sqlc.narg(sebelum)::timestamptz IS NULL OR l.created_at < sqlc.narg(sebelum)::timestamptz)
  AND (sqlc.narg(search)::text IS NULL
    OR u.nama ILIKE '%' || sqlc.narg(search)::text || '%'
    OR l.aktivitas ILIKE '%' || sqlc.narg(search)::text || '%')
ORDER BY l.created_at DESC, l.id DESC
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: CountLogAktivitas :one
SELECT COUNT(*)
FROM log_aktivitas l
LEFT JOIN users u ON u.id = l.user_id
WHERE (sqlc.narg(dari)::timestamptz IS NULL OR l.created_at >= sqlc.narg(dari)::timestamptz)
  AND (sqlc.narg(sebelum)::timestamptz IS NULL OR l.created_at < sqlc.narg(sebelum)::timestamptz)
  AND (sqlc.narg(search)::text IS NULL
    OR u.nama ILIKE '%' || sqlc.narg(search)::text || '%'
    OR l.aktivitas ILIKE '%' || sqlc.narg(search)::text || '%');
