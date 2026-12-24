-- name: ListPengajarAktifByIDs :many
SELECT id FROM users WHERE id = ANY(@ids::uuid[]) AND is_active FOR SHARE;

-- name: TambahTutorMapel :execrows
INSERT INTO mapel_tutor (user_id, mapel_id)
SELECT unnest(@user_ids::uuid[]), @mapel_id::bigint
ON CONFLICT DO NOTHING;

-- name: ListMapelTutor :many
SELECT m.id, m.nama_mapel, m.is_active
FROM mapel m
WHERE (sqlc.narg(is_active)::boolean IS NULL OR m.is_active = sqlc.narg(is_active)::boolean)
  AND (sqlc.narg(mapel_id)::bigint IS NULL OR m.id = sqlc.narg(mapel_id)::bigint)
  AND (
    sqlc.narg(search)::text IS NULL
    OR m.nama_mapel ILIKE '%' || sqlc.narg(search)::text || '%'
    OR EXISTS (
      SELECT 1 FROM mapel_tutor tm JOIN users u ON u.id = tm.user_id
      WHERE tm.mapel_id = m.id AND u.is_active
        AND u.nama ILIKE '%' || sqlc.narg(search)::text || '%'
    )
  )
ORDER BY LOWER(m.nama_mapel), m.id
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: CountMapelTutor :one
SELECT COUNT(*)
FROM mapel m
WHERE (sqlc.narg(is_active)::boolean IS NULL OR m.is_active = sqlc.narg(is_active)::boolean)
  AND (sqlc.narg(mapel_id)::bigint IS NULL OR m.id = sqlc.narg(mapel_id)::bigint)
  AND (
    sqlc.narg(search)::text IS NULL
    OR m.nama_mapel ILIKE '%' || sqlc.narg(search)::text || '%'
    OR EXISTS (
      SELECT 1 FROM mapel_tutor tm JOIN users u ON u.id = tm.user_id
      WHERE tm.mapel_id = m.id AND u.is_active
        AND u.nama ILIKE '%' || sqlc.narg(search)::text || '%'
    )
  );

-- name: ListPengajarByMapel :many
SELECT tm.mapel_id, u.id, u.nama
FROM mapel_tutor tm
JOIN users u ON u.id = tm.user_id
WHERE tm.mapel_id = ANY(@mapel_ids::bigint[]) AND u.is_active
ORDER BY tm.mapel_id, LOWER(u.nama), u.id;

-- name: HapusTutorMapel :execrows
DELETE FROM mapel_tutor WHERE mapel_id = @mapel_id::bigint AND user_id = @user_id::uuid;
