-- name: CreateSiswa :one
WITH s AS (
    INSERT INTO siswa (id, nisn, nama_siswa, nickname, jenjang_id, kelas, sekolah, nama_wali, no_hp_wali, email_wali, alamat, catatan)
    VALUES (@id, sqlc.narg(nisn), @nama_siswa, @nickname, @jenjang_id, @kelas, @sekolah, sqlc.narg(nama_wali), sqlc.narg(no_hp_wali), sqlc.narg(email_wali), sqlc.narg(alamat), sqlc.narg(catatan))
    RETURNING id, nisn, nama_siswa, nickname, jenjang_id, kelas, sekolah, nama_wali, no_hp_wali, email_wali, alamat, catatan, is_active, created_at, updated_at
)
SELECT s.id, s.nisn, s.nama_siswa, s.nickname, s.jenjang_id, j.nama_jenjang, s.kelas, s.sekolah, s.nama_wali, s.no_hp_wali, s.email_wali, s.alamat, s.catatan, s.is_active, s.created_at, s.updated_at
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
SELECT s.id, s.nisn, s.nama_siswa, s.nickname, s.jenjang_id, j.nama_jenjang, s.kelas, s.sekolah, s.nama_wali, s.no_hp_wali, s.email_wali, s.alamat, s.catatan, s.is_active, s.created_at, s.updated_at
FROM siswa s
JOIN jenjang j ON j.id = s.jenjang_id
WHERE s.id = $1;

-- name: LockSiswaUntukUbah :one
SELECT jenjang_id, kelas FROM siswa WHERE id = $1 FOR NO KEY UPDATE;

-- name: UpdateSiswa :one
WITH u AS (
    UPDATE siswa s SET
        nisn = CASE WHEN @set_nisn::boolean THEN sqlc.narg(nisn)::varchar ELSE s.nisn END,
        nama_siswa = CASE WHEN @set_nama_siswa::boolean THEN @nama_siswa::varchar ELSE s.nama_siswa END,
        nickname = CASE WHEN @set_nickname::boolean THEN @nickname::varchar ELSE s.nickname END,
        jenjang_id = CASE WHEN @set_jenjang::boolean THEN @jenjang_id::bigint ELSE s.jenjang_id END,
        kelas = CASE WHEN @set_kelas::boolean THEN @kelas::smallint ELSE s.kelas END,
        sekolah = CASE WHEN @set_sekolah::boolean THEN @sekolah::varchar ELSE s.sekolah END,
        nama_wali = CASE WHEN @set_nama_wali::boolean THEN sqlc.narg(nama_wali)::varchar ELSE s.nama_wali END,
        no_hp_wali = CASE WHEN @set_no_hp_wali::boolean THEN sqlc.narg(no_hp_wali)::varchar ELSE s.no_hp_wali END,
        email_wali = CASE WHEN @set_email_wali::boolean THEN sqlc.narg(email_wali)::varchar ELSE s.email_wali END,
        alamat = CASE WHEN @set_alamat::boolean THEN sqlc.narg(alamat)::text ELSE s.alamat END,
        catatan = CASE WHEN @set_catatan::boolean THEN sqlc.narg(catatan)::text ELSE s.catatan END
    WHERE s.id = @id::uuid
    RETURNING s.id, s.nisn, s.nama_siswa, s.nickname, s.jenjang_id, s.kelas, s.sekolah, s.nama_wali, s.no_hp_wali, s.email_wali, s.alamat, s.catatan, s.is_active, s.created_at, s.updated_at
)
SELECT u.id, u.nisn, u.nama_siswa, u.nickname, u.jenjang_id, j.nama_jenjang, u.kelas, u.sekolah, u.nama_wali, u.no_hp_wali, u.email_wali, u.alamat, u.catatan, u.is_active, u.created_at, u.updated_at
FROM u
JOIN jenjang j ON j.id = u.jenjang_id;

-- name: LockStatusSiswa :one
SELECT is_active FROM siswa WHERE id = $1 FOR NO KEY UPDATE;

-- name: PertemuanTerjadwalSiswa :one
SELECT m.nama_mapel, p.tanggal
FROM pertemuan_siswa ps
JOIN pertemuan p ON p.id = ps.pertemuan_id
JOIN mapel m ON m.id = p.mapel_id
WHERE ps.siswa_id = $1 AND p.status = 'terjadwal'
ORDER BY p.tanggal, p.jam_mulai, p.id
LIMIT 1;

-- name: UbahStatusSiswa :exec
UPDATE siswa SET is_active = @is_active::boolean WHERE id = @id::uuid;

-- name: DeleteSiswa :execrows
DELETE FROM siswa WHERE id = $1;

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

-- name: ListTutorSiswa :many
SELECT st.mapel_id, u.id, u.nama
FROM siswa_tutor st
JOIN users u ON u.id = st.tutor_id
WHERE st.siswa_id = $1 AND u.is_active
ORDER BY st.mapel_id, LOWER(u.nama), u.id;

-- name: SiswaAda :one
SELECT EXISTS (SELECT 1 FROM siswa WHERE id = $1);

-- name: GetTarifSiswa :one
SELECT s.nama_siswa, j.nama_jenjang, m.nama_mapel, t.tarif, t.catatan
FROM tarif_siswa t
JOIN siswa s ON s.id = t.siswa_id
JOIN jenjang j ON j.id = t.jenjang_id
JOIN mapel m ON m.id = t.mapel_id
WHERE t.id = $1;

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

-- name: LockTarifSiswaSatuMapel :many
SELECT ts.id, ts.siswa_id, ts.mapel_id
FROM tarif_siswa ts
WHERE (ts.siswa_id, ts.mapel_id) = (SELECT t.siswa_id, t.mapel_id FROM tarif_siswa t WHERE t.id = @id::uuid)
ORDER BY ts.id
FOR UPDATE OF ts;

-- name: DeleteTutorSiswaMapel :exec
DELETE FROM siswa_tutor WHERE siswa_id = @siswa_id::uuid AND mapel_id = @mapel_id::bigint;

-- name: DeleteTarifSiswa :execrows
DELETE FROM tarif_siswa WHERE id = $1;
