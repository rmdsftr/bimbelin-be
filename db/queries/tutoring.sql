-- name: ListTutorAktifByIDs :many
SELECT id FROM users WHERE id = ANY(@ids::uuid[]) AND is_active FOR SHARE;

-- name: TambahTutorMapel :many
WITH baru AS (
    INSERT INTO mapel_tutor (user_id, mapel_id)
    SELECT unnest(@user_ids::uuid[]), @mapel_id::bigint
    ON CONFLICT DO NOTHING
    RETURNING user_id, mapel_id
)
SELECT u.nama, m.nama_mapel
FROM baru
JOIN users u ON u.id = baru.user_id
JOIN mapel m ON m.id = baru.mapel_id
ORDER BY LOWER(u.nama), u.id;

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

-- name: ListTutorByMapel :many
SELECT tm.mapel_id, u.id, u.nama
FROM mapel_tutor tm
JOIN users u ON u.id = tm.user_id
WHERE tm.mapel_id = ANY(@mapel_ids::bigint[]) AND u.is_active
ORDER BY tm.mapel_id, LOWER(u.nama), u.id;

-- name: GetTutorMapelUntukHapus :one
SELECT u.nama, m.nama_mapel, EXISTS (
    SELECT 1 FROM pertemuan_tutor pt
    JOIN pertemuan p ON p.id = pt.pertemuan_id
    WHERE pt.tutor_id = tm.user_id AND p.mapel_id = tm.mapel_id
) AS sudah_ada_pertemuan
FROM mapel_tutor tm
JOIN users u ON u.id = tm.user_id
JOIN mapel m ON m.id = tm.mapel_id
WHERE tm.mapel_id = @mapel_id::bigint AND tm.user_id = @user_id::uuid;

-- name: HapusTutorMapel :execrows
DELETE FROM mapel_tutor WHERE mapel_id = @mapel_id::bigint AND user_id = @user_id::uuid;

-- name: LockTarifUntukTutor :many
SELECT id FROM tarif_siswa
WHERE siswa_id = @siswa_id::uuid AND mapel_id = @mapel_id::bigint
ORDER BY id
FOR KEY SHARE;

-- name: ListTutorUntukSiswa :many
SELECT u.id, u.nama, u.is_active
FROM mapel_tutor tm
JOIN users u ON u.id = tm.user_id
WHERE tm.mapel_id = @mapel_id::bigint AND tm.user_id = ANY(@ids::uuid[])
ORDER BY u.id
FOR SHARE OF tm, u;

-- name: TambahSiswaTutor :many
WITH baru AS (
    INSERT INTO siswa_tutor (siswa_id, mapel_id, tutor_id)
    SELECT @siswa_id::uuid, @mapel_id::bigint, unnest(@tutor_ids::uuid[])
    ON CONFLICT DO NOTHING
    RETURNING siswa_id, mapel_id, tutor_id
)
SELECT s.nama_siswa, m.nama_mapel, u.nama
FROM baru
JOIN siswa s ON s.id = baru.siswa_id
JOIN mapel m ON m.id = baru.mapel_id
JOIN users u ON u.id = baru.tutor_id
ORDER BY LOWER(u.nama), u.id;

-- name: HapusSiswaTutor :one
WITH hapus AS (
    DELETE FROM siswa_tutor
    WHERE siswa_id = @siswa_id::uuid AND mapel_id = @mapel_id::bigint AND tutor_id = @tutor_id::uuid
    RETURNING siswa_id, mapel_id, tutor_id
)
SELECT s.nama_siswa, m.nama_mapel, u.nama
FROM hapus
JOIN siswa s ON s.id = hapus.siswa_id
JOIN mapel m ON m.id = hapus.mapel_id
JOIN users u ON u.id = hapus.tutor_id;

-- name: ListPertemuanTutor :many
SELECT p.id, p.status, p.catatan, p.mapel_id, m.nama_mapel, p.lokasi, p.tanggal, p.jam_mulai, p.durasi_menit
FROM pertemuan p
JOIN pertemuan_tutor tp ON tp.pertemuan_id = p.id AND tp.tutor_id = @tutor_id::uuid
JOIN mapel m ON m.id = p.mapel_id
WHERE (sqlc.narg(tanggal_dari)::date IS NULL OR p.tanggal >= sqlc.narg(tanggal_dari)::date)
  AND (sqlc.narg(tanggal_sampai)::date IS NULL OR p.tanggal <= sqlc.narg(tanggal_sampai)::date)
  AND (sqlc.narg(status)::text[] IS NULL OR p.status::text = ANY(sqlc.narg(status)::text[]))
  AND (sqlc.narg(mapel_id)::bigint IS NULL OR p.mapel_id = sqlc.narg(mapel_id)::bigint)
  AND (sqlc.narg(search)::text IS NULL
    OR m.nama_mapel ILIKE '%' || sqlc.narg(search)::text || '%'
    OR EXISTS (
        SELECT 1 FROM pertemuan_siswa ps JOIN siswa s ON s.id = ps.siswa_id
        WHERE ps.pertemuan_id = p.id AND s.nama_siswa ILIKE '%' || sqlc.narg(search)::text || '%'
    )
    OR EXISTS (
        SELECT 1 FROM pertemuan_tutor pt JOIN users u ON u.id = pt.tutor_id
        WHERE pt.pertemuan_id = p.id AND u.nama ILIKE '%' || sqlc.narg(search)::text || '%'
    ))
ORDER BY
    CASE WHEN @urutan_asc::boolean THEN p.tanggal END ASC,
    CASE WHEN @urutan_asc::boolean THEN p.jam_mulai END ASC,
    CASE WHEN @urutan_asc::boolean THEN p.created_at END ASC,
    CASE WHEN NOT @urutan_asc::boolean THEN p.tanggal END DESC,
    CASE WHEN NOT @urutan_asc::boolean THEN p.jam_mulai END DESC,
    CASE WHEN NOT @urutan_asc::boolean THEN p.created_at END DESC,
    p.id
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: CountPertemuanTutor :one
SELECT COUNT(*)
FROM pertemuan p
JOIN pertemuan_tutor tp ON tp.pertemuan_id = p.id AND tp.tutor_id = @tutor_id::uuid
JOIN mapel m ON m.id = p.mapel_id
WHERE (sqlc.narg(tanggal_dari)::date IS NULL OR p.tanggal >= sqlc.narg(tanggal_dari)::date)
  AND (sqlc.narg(tanggal_sampai)::date IS NULL OR p.tanggal <= sqlc.narg(tanggal_sampai)::date)
  AND (sqlc.narg(status)::text[] IS NULL OR p.status::text = ANY(sqlc.narg(status)::text[]))
  AND (sqlc.narg(mapel_id)::bigint IS NULL OR p.mapel_id = sqlc.narg(mapel_id)::bigint)
  AND (sqlc.narg(search)::text IS NULL
    OR m.nama_mapel ILIKE '%' || sqlc.narg(search)::text || '%'
    OR EXISTS (
        SELECT 1 FROM pertemuan_siswa ps JOIN siswa s ON s.id = ps.siswa_id
        WHERE ps.pertemuan_id = p.id AND s.nama_siswa ILIKE '%' || sqlc.narg(search)::text || '%'
    )
    OR EXISTS (
        SELECT 1 FROM pertemuan_tutor pt JOIN users u ON u.id = pt.tutor_id
        WHERE pt.pertemuan_id = p.id AND u.nama ILIKE '%' || sqlc.narg(search)::text || '%'
    ));

-- name: TutorAda :one
SELECT EXISTS (SELECT 1 FROM users WHERE id = $1);

-- name: ListMapelByTutor :many
SELECT m.id, m.nama_mapel,
       (SELECT COUNT(*) FROM materi mt WHERE mt.mapel_id = m.id) AS total_materi
FROM mapel_tutor tm
JOIN mapel m ON m.id = tm.mapel_id
WHERE tm.user_id = @tutor_id::uuid AND m.is_active
ORDER BY LOWER(m.nama_mapel), m.id
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: CountMapelByTutor :one
SELECT COUNT(*)
FROM mapel_tutor tm
JOIN mapel m ON m.id = tm.mapel_id
WHERE tm.user_id = @tutor_id::uuid AND m.is_active;

-- name: ListCalonSiswaByTutor :many
SELECT s.id, s.nama_siswa, s.kelas, s.jenjang_id, j.nama_jenjang, j.default_durasi_menit
FROM siswa_tutor st
JOIN mapel m ON m.id = st.mapel_id
JOIN siswa s ON s.id = st.siswa_id
JOIN tarif_siswa ts ON ts.siswa_id = s.id AND ts.mapel_id = m.id AND ts.jenjang_id = s.jenjang_id
JOIN jenjang j ON j.id = s.jenjang_id
WHERE st.tutor_id = @tutor_id::uuid AND m.id = @mapel_id::bigint AND m.is_active AND s.is_active
  AND (sqlc.narg(search)::text IS NULL OR s.nama_siswa ILIKE '%' || sqlc.narg(search)::text || '%')
ORDER BY LOWER(s.nama_siswa), s.id
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: CountCalonSiswaByTutor :one
SELECT COUNT(*)
FROM siswa_tutor st
JOIN mapel m ON m.id = st.mapel_id
JOIN siswa s ON s.id = st.siswa_id
JOIN tarif_siswa ts ON ts.siswa_id = s.id AND ts.mapel_id = m.id AND ts.jenjang_id = s.jenjang_id
WHERE st.tutor_id = @tutor_id::uuid AND m.id = @mapel_id::bigint AND m.is_active AND s.is_active
  AND (sqlc.narg(search)::text IS NULL OR s.nama_siswa ILIKE '%' || sqlc.narg(search)::text || '%');

-- name: ListSiswaByTutor :many
SELECT s.id, s.nama_siswa, s.kelas, j.nama_jenjang, s.sekolah
FROM pertemuan_tutor pt
JOIN pertemuan p ON p.id = pt.pertemuan_id
JOIN pertemuan_siswa ps ON ps.pertemuan_id = p.id
JOIN siswa s ON s.id = ps.siswa_id
JOIN jenjang j ON j.id = s.jenjang_id
JOIN mapel m ON m.id = p.mapel_id
WHERE pt.tutor_id = @tutor_id::uuid AND p.status = 'selesai' AND ps.is_hadir
  AND (sqlc.narg(mapel_id)::bigint IS NULL OR p.mapel_id = sqlc.narg(mapel_id)::bigint)
  AND (sqlc.narg(jenjang)::text IS NULL OR LOWER(j.nama_jenjang) = LOWER(sqlc.narg(jenjang)::text))
  AND (sqlc.narg(search)::text IS NULL
    OR s.nama_siswa ILIKE '%' || sqlc.narg(search)::text || '%'
    OR m.nama_mapel ILIKE '%' || sqlc.narg(search)::text || '%')
GROUP BY s.id, j.id
ORDER BY LOWER(s.nama_siswa), s.id
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: CountSiswaByTutor :one
SELECT COUNT(DISTINCT ps.siswa_id)
FROM pertemuan_tutor pt
JOIN pertemuan p ON p.id = pt.pertemuan_id
JOIN pertemuan_siswa ps ON ps.pertemuan_id = p.id
JOIN siswa s ON s.id = ps.siswa_id
JOIN jenjang j ON j.id = s.jenjang_id
JOIN mapel m ON m.id = p.mapel_id
WHERE pt.tutor_id = @tutor_id::uuid AND p.status = 'selesai' AND ps.is_hadir
  AND (sqlc.narg(mapel_id)::bigint IS NULL OR p.mapel_id = sqlc.narg(mapel_id)::bigint)
  AND (sqlc.narg(jenjang)::text IS NULL OR LOWER(j.nama_jenjang) = LOWER(sqlc.narg(jenjang)::text))
  AND (sqlc.narg(search)::text IS NULL
    OR s.nama_siswa ILIKE '%' || sqlc.narg(search)::text || '%'
    OR m.nama_mapel ILIKE '%' || sqlc.narg(search)::text || '%');

-- name: ListMapelBySiswaTutor :many
SELECT ps.siswa_id, m.id, m.nama_mapel
FROM pertemuan_tutor pt
JOIN pertemuan p ON p.id = pt.pertemuan_id
JOIN pertemuan_siswa ps ON ps.pertemuan_id = p.id
JOIN mapel m ON m.id = p.mapel_id
WHERE pt.tutor_id = @tutor_id::uuid AND p.status = 'selesai' AND ps.is_hadir
  AND ps.siswa_id = ANY(@siswa_ids::uuid[])
GROUP BY ps.siswa_id, m.id
ORDER BY ps.siswa_id, LOWER(m.nama_mapel), m.id;
