-- name: GetSiswaUntukLaporan :one
SELECT nama_siswa, nickname FROM siswa WHERE id = $1;

-- name: GetPertemuanSiswaUntukLaporan :many
SELECT ps.id, ps.siswa_id, ps.is_hadir,
       p.id AS pertemuan_id, p.status, p.tanggal, p.jam_mulai, p.durasi_menit,
       p.mapel_id, m.nama_mapel,
       EXISTS (
           SELECT 1 FROM penilaian pn
           WHERE pn.pertemuan_siswa_id = ps.id AND pn.status = 'final'
       ) AS ada_penilaian,
       EXISTS (
           SELECT 1 FROM laporan_pertemuan lp
           WHERE lp.pertemuan_siswa_id = ps.id
       ) AS sudah_dilaporkan
FROM pertemuan_siswa ps
JOIN pertemuan p ON p.id = ps.pertemuan_id
JOIN mapel m ON m.id = p.mapel_id
WHERE ps.id = ANY(@ids::uuid[])
ORDER BY p.tanggal, p.jam_mulai, ps.id;

-- name: CreateLaporanSiswa :exec
INSERT INTO laporan_siswa (id, siswa_id, mapel_id, periode_mulai, periode_selesai, narasi, created_by)
VALUES (@id::uuid, @siswa_id::uuid, @mapel_id::bigint, @periode_mulai::date, @periode_selesai::date, @narasi::text, @created_by::uuid);

-- name: CreateLaporanPertemuan :exec
INSERT INTO laporan_pertemuan (laporan_id, pertemuan_siswa_id)
SELECT @laporan_id::uuid, unnest(@pertemuan_siswa_ids::uuid[]);

-- name: GetLaporanSiswa :one
SELECT l.id, l.siswa_id, s.nama_siswa, l.mapel_id, m.nama_mapel,
       l.periode_mulai, l.periode_selesai, l.narasi, l.status,
       l.created_by, u.nama AS nama_pembuat, l.created_at
FROM laporan_siswa l
JOIN siswa s ON s.id = l.siswa_id
JOIN mapel m ON m.id = l.mapel_id
LEFT JOIN users u ON u.id = l.created_by
WHERE l.id = $1;

-- name: ListPertemuanLaporan :many
SELECT lp.laporan_id, lp.pertemuan_siswa_id, p.id AS pertemuan_id, p.tanggal, p.jam_mulai, p.durasi_menit
FROM laporan_pertemuan lp
JOIN pertemuan_siswa ps ON ps.id = lp.pertemuan_siswa_id
JOIN pertemuan p ON p.id = ps.pertemuan_id
WHERE lp.laporan_id = ANY(@laporan_ids::uuid[])
ORDER BY lp.laporan_id, p.tanggal, p.jam_mulai, lp.pertemuan_siswa_id;

-- name: ListRataNilaiPertemuanSiswa :many
SELECT pn.pertemuan_siswa_id, ROUND(AVG(kp.nilai))::int AS rata_nilai
FROM penilaian pn
JOIN komponen_penilaian kp ON kp.penilaian_id = pn.id
WHERE pn.pertemuan_siswa_id = ANY(@pertemuan_siswa_ids::uuid[])
  AND pn.status = 'final'
  AND kp.nilai IS NOT NULL
GROUP BY pn.pertemuan_siswa_id;

-- name: ListLaporanSiswa :many
SELECT l.id, l.siswa_id, s.nama_siswa, l.mapel_id, m.nama_mapel,
       l.periode_mulai, l.periode_selesai, l.narasi, l.status,
       l.created_by, u.nama AS nama_pembuat, l.created_at
FROM laporan_siswa l
JOIN siswa s ON s.id = l.siswa_id
JOIN mapel m ON m.id = l.mapel_id
LEFT JOIN users u ON u.id = l.created_by
WHERE l.siswa_id = @siswa_id::uuid
  AND (sqlc.narg(mapel_id)::bigint IS NULL OR l.mapel_id = sqlc.narg(mapel_id)::bigint)
  AND (sqlc.narg(status)::text IS NULL OR l.status::text = sqlc.narg(status)::text)
  AND (sqlc.narg(tanggal_dari)::date IS NULL OR l.periode_selesai >= sqlc.narg(tanggal_dari)::date)
  AND (sqlc.narg(tanggal_sampai)::date IS NULL OR l.periode_mulai <= sqlc.narg(tanggal_sampai)::date)
ORDER BY
    CASE WHEN @urutan_asc::boolean THEN l.periode_mulai END ASC,
    CASE WHEN @urutan_asc::boolean THEN l.created_at END ASC,
    CASE WHEN @urutan_asc::boolean THEN l.id END ASC,
    CASE WHEN NOT @urutan_asc::boolean THEN l.periode_mulai END DESC,
    CASE WHEN NOT @urutan_asc::boolean THEN l.created_at END DESC,
    CASE WHEN NOT @urutan_asc::boolean THEN l.id END DESC
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: CountLaporanSiswa :one
SELECT COUNT(*)
FROM laporan_siswa l
WHERE l.siswa_id = @siswa_id::uuid
  AND (sqlc.narg(mapel_id)::bigint IS NULL OR l.mapel_id = sqlc.narg(mapel_id)::bigint)
  AND (sqlc.narg(status)::text IS NULL OR l.status::text = sqlc.narg(status)::text)
  AND (sqlc.narg(tanggal_dari)::date IS NULL OR l.periode_selesai >= sqlc.narg(tanggal_dari)::date)
  AND (sqlc.narg(tanggal_sampai)::date IS NULL OR l.periode_mulai <= sqlc.narg(tanggal_sampai)::date);

-- name: LockLaporanUntukUbah :one
SELECT l.status, l.periode_mulai, l.periode_selesai, m.nama_mapel, s.nama_siswa
FROM laporan_siswa l
JOIN mapel m ON m.id = l.mapel_id
JOIN siswa s ON s.id = l.siswa_id
WHERE l.id = $1
FOR NO KEY UPDATE OF l;

-- name: UbahLaporan :exec
UPDATE laporan_siswa l
SET narasi = CASE WHEN @set_narasi::boolean THEN @narasi::text ELSE l.narasi END,
    periode_mulai = @periode_mulai::date,
    periode_selesai = @periode_selesai::date
WHERE l.id = @id::uuid;

-- name: HapusLaporan :exec
DELETE FROM laporan_siswa WHERE id = $1;

-- name: UbahStatusLaporan :exec
UPDATE laporan_siswa SET status = @status::status_dokumen_enum WHERE id = @id::uuid;

-- name: GetLaporanPDF :one
SELECT l.status, l.periode_mulai, l.periode_selesai, l.narasi, m.nama_mapel,
       s.nama_siswa, s.kelas, j.nama_jenjang, s.sekolah,
       (SELECT COUNT(*) FROM laporan_pertemuan lp WHERE lp.laporan_id = l.id) AS jumlah_pertemuan
FROM laporan_siswa l
JOIN siswa s ON s.id = l.siswa_id
JOIN jenjang j ON j.id = s.jenjang_id
JOIN mapel m ON m.id = l.mapel_id
WHERE l.id = $1;

-- name: ListMateriLaporan :many
SELECT mt.topik
FROM laporan_pertemuan lp
JOIN pertemuan_siswa ps ON ps.id = lp.pertemuan_siswa_id
JOIN pertemuan p ON p.id = ps.pertemuan_id
JOIN pertemuan_materi pm ON pm.pertemuan_id = p.id
JOIN materi mt ON mt.id = pm.materi_id
WHERE lp.laporan_id = $1
GROUP BY mt.id, mt.topik
ORDER BY MIN(p.tanggal + p.jam_mulai), MIN(pm.urutan), mt.id;
