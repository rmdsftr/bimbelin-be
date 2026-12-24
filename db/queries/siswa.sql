-- name: CreateSiswa :one
WITH s AS (
    INSERT INTO siswa (id, nisn, nama_siswa, jenjang_id, kelas, sekolah, nama_wali, no_hp_wali, email_wali, alamat, catatan)
    VALUES (@id, sqlc.narg(nisn), @nama_siswa, @jenjang_id, @kelas, @sekolah, sqlc.narg(nama_wali), sqlc.narg(no_hp_wali), sqlc.narg(email_wali), sqlc.narg(alamat), sqlc.narg(catatan))
    RETURNING id, nisn, nama_siswa, jenjang_id, kelas, sekolah, nama_wali, no_hp_wali, email_wali, alamat, catatan, is_active, created_at, updated_at
)
SELECT s.id, s.nisn, s.nama_siswa, s.jenjang_id, j.nama_jenjang, s.kelas, s.sekolah, s.nama_wali, s.no_hp_wali, s.email_wali, s.alamat, s.catatan, s.is_active, s.created_at, s.updated_at
FROM s
JOIN jenjang j ON j.id = s.jenjang_id;

-- name: ListSekolah :many
SELECT sekolah
FROM siswa
WHERE sqlc.narg(search)::text IS NULL OR sekolah ILIKE '%' || sqlc.narg(search)::text || '%'
GROUP BY sekolah
ORDER BY COUNT(*) DESC, LOWER(sekolah)
LIMIT 10;

-- name: ListSiswa :many
SELECT s.id, s.nama_siswa, j.nama_jenjang, s.kelas, s.sekolah, s.is_active
FROM siswa s
JOIN jenjang j ON j.id = s.jenjang_id
WHERE (sqlc.narg(search)::text IS NULL OR s.nama_siswa ILIKE '%' || sqlc.narg(search)::text || '%')
  AND (sqlc.narg(is_active)::boolean IS NULL OR s.is_active = sqlc.narg(is_active)::boolean)
  AND (sqlc.narg(jenjang)::text IS NULL OR LOWER(j.nama_jenjang) = LOWER(sqlc.narg(jenjang)::text))
ORDER BY s.kelas DESC, LOWER(s.nama_siswa), s.id
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: CountSiswa :one
SELECT COUNT(*)
FROM siswa s
JOIN jenjang j ON j.id = s.jenjang_id
WHERE (sqlc.narg(search)::text IS NULL OR s.nama_siswa ILIKE '%' || sqlc.narg(search)::text || '%')
  AND (sqlc.narg(is_active)::boolean IS NULL OR s.is_active = sqlc.narg(is_active)::boolean)
  AND (sqlc.narg(jenjang)::text IS NULL OR LOWER(j.nama_jenjang) = LOWER(sqlc.narg(jenjang)::text));

-- name: GetSiswa :one
SELECT s.id, s.nisn, s.nama_siswa, s.jenjang_id, j.nama_jenjang, s.kelas, s.sekolah, s.nama_wali, s.no_hp_wali, s.email_wali, s.alamat, s.catatan, s.is_active, s.created_at, s.updated_at
FROM siswa s
JOIN jenjang j ON j.id = s.jenjang_id
WHERE s.id = $1;

-- name: RingkasanSiswa :one
SELECT
    COUNT(*) AS total_siswa,
    COUNT(*) FILTER (WHERE is_active) AS total_siswa_aktif,
    COUNT(DISTINCT LOWER(sekolah)) AS total_sekolah
FROM siswa;

-- name: GetRentangKelasJenjang :one
SELECT nama_jenjang, kelas_min, kelas_max FROM jenjang WHERE id = $1 FOR SHARE;

-- name: GetSiswaUntukTarif :one
SELECT jenjang_id, is_active FROM siswa WHERE id = $1 FOR SHARE;

-- name: CreateTarifSiswa :one
WITH t AS (
    INSERT INTO tarif_siswa (id, siswa_id, jenjang_id, mapel_id, tarif, catatan)
    VALUES (@id, @siswa_id, @jenjang_id, @mapel_id, @tarif, sqlc.narg(catatan))
    RETURNING id, siswa_id, jenjang_id, mapel_id, tarif, catatan
)
SELECT t.id, t.siswa_id, t.jenjang_id, j.nama_jenjang, t.mapel_id, m.nama_mapel, t.tarif, t.catatan
FROM t
JOIN jenjang j ON j.id = t.jenjang_id
JOIN mapel m ON m.id = t.mapel_id;

-- name: ListTarifSiswa :many
SELECT t.id, t.jenjang_id, j.nama_jenjang, t.mapel_id, m.nama_mapel, t.tarif, t.catatan
FROM tarif_siswa t
JOIN jenjang j ON j.id = t.jenjang_id
JOIN mapel m ON m.id = t.mapel_id
WHERE t.siswa_id = $1
ORDER BY j.urutan, LOWER(m.nama_mapel), t.id;

-- name: SiswaAda :one
SELECT EXISTS (SELECT 1 FROM siswa WHERE id = $1);

-- name: UpdateTarifSiswa :one
WITH t AS (
    UPDATE tarif_siswa ts SET
        tarif = CASE WHEN @set_tarif::boolean THEN @tarif::numeric ELSE ts.tarif END,
        catatan = CASE WHEN @set_catatan::boolean THEN sqlc.narg(catatan)::varchar ELSE ts.catatan END
    WHERE ts.id = @id::uuid
    RETURNING ts.id, ts.siswa_id, ts.jenjang_id, ts.mapel_id, ts.tarif, ts.catatan
)
SELECT t.id, t.siswa_id, t.jenjang_id, j.nama_jenjang, t.mapel_id, m.nama_mapel, t.tarif, t.catatan
FROM t
JOIN jenjang j ON j.id = t.jenjang_id
JOIN mapel m ON m.id = t.mapel_id;

-- name: DeleteTarifSiswa :execrows
DELETE FROM tarif_siswa WHERE id = $1;
