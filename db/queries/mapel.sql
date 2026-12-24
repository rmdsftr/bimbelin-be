-- name: CreateMapel :exec
INSERT INTO mapel (nama_mapel) VALUES ($1);

-- name: ListMapel :many
SELECT m.id, m.nama_mapel, m.is_active,
       (SELECT COUNT(*) FROM materi mt WHERE mt.mapel_id = m.id) AS total_materi,
       (SELECT COUNT(*) FROM mapel_tutor tm JOIN users u ON u.id = tm.user_id
        WHERE tm.mapel_id = m.id AND u.is_active) AS total_tutor
FROM mapel m
WHERE (sqlc.narg(is_active)::boolean IS NULL OR m.is_active = sqlc.narg(is_active)::boolean)
ORDER BY LOWER(m.nama_mapel), m.id
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: CountMapel :one
SELECT COUNT(*) FROM mapel
WHERE (sqlc.narg(is_active)::boolean IS NULL OR is_active = sqlc.narg(is_active)::boolean);

-- name: UpdateMapel :execrows
UPDATE mapel SET nama_mapel = $1 WHERE id = $2;

-- name: LockMapel :one
SELECT id FROM mapel WHERE id = $1 FOR UPDATE;

-- name: MapelDipakai :one
SELECT EXISTS (
    SELECT 1 FROM materi mt WHERE mt.mapel_id = @id::bigint
    UNION ALL
    SELECT 1 FROM mapel_tutor tm WHERE tm.mapel_id = @id::bigint
    UNION ALL
    SELECT 1 FROM tarif_siswa ts WHERE ts.mapel_id = @id::bigint
    UNION ALL
    SELECT 1 FROM laporan_siswa ls WHERE ls.mapel_id = @id::bigint
    UNION ALL
    SELECT 1 FROM pertemuan p WHERE p.mapel_id = @id::bigint
) AS dipakai;

-- name: DeleteMapel :exec
DELETE FROM mapel WHERE id = $1;

-- name: NonaktifkanMapel :exec
UPDATE mapel SET is_active = FALSE WHERE id = $1;

-- name: AktifkanMapel :execrows
UPDATE mapel SET is_active = TRUE WHERE id = $1;

-- name: GetMapelByNama :one
SELECT id, nama_mapel, is_active FROM mapel WHERE LOWER(nama_mapel) = LOWER(@nama::text);
