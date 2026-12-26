-- name: ListSiswaCalonTagihan :many
SELECT s.id, s.nama_siswa,
       COUNT(*) AS jumlah_pertemuan,
       COALESCE(SUM(ps.tarif + ps.biaya_tambahan), 0)::numeric AS subtotal
FROM pertemuan_siswa ps
JOIN pertemuan p ON p.id = ps.pertemuan_id
JOIN siswa s ON s.id = ps.siswa_id
WHERE p.status = 'selesai'
  AND ps.is_hadir
  AND NOT EXISTS (SELECT 1 FROM tagihan_item ti WHERE ti.pertemuan_siswa_id = ps.id)
  AND (sqlc.narg(search)::text IS NULL OR s.nama_siswa ILIKE '%' || sqlc.narg(search)::text || '%')
GROUP BY s.id, s.nama_siswa
ORDER BY LOWER(s.nama_siswa), s.id
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: CountSiswaCalonTagihan :one
SELECT COUNT(DISTINCT ps.siswa_id)
FROM pertemuan_siswa ps
JOIN pertemuan p ON p.id = ps.pertemuan_id
JOIN siswa s ON s.id = ps.siswa_id
WHERE p.status = 'selesai'
  AND ps.is_hadir
  AND NOT EXISTS (SELECT 1 FROM tagihan_item ti WHERE ti.pertemuan_siswa_id = ps.id)
  AND (sqlc.narg(search)::text IS NULL OR s.nama_siswa ILIKE '%' || sqlc.narg(search)::text || '%');

-- name: ListCalonTagihanBySiswa :many
SELECT ps.id, ps.siswa_id, p.id AS pertemuan_id,
       p.mapel_id, m.nama_mapel,
       p.tanggal, p.jam_mulai, p.durasi_menit,
       ps.tarif, ps.biaya_tambahan,
       (ps.tarif + ps.biaya_tambahan)::numeric AS jumlah
FROM pertemuan_siswa ps
JOIN pertemuan p ON p.id = ps.pertemuan_id
JOIN mapel m ON m.id = p.mapel_id
WHERE ps.siswa_id = ANY(@siswa_ids::uuid[])
  AND p.status = 'selesai'
  AND ps.is_hadir
  AND NOT EXISTS (SELECT 1 FROM tagihan_item ti WHERE ti.pertemuan_siswa_id = ps.id)
ORDER BY ps.siswa_id, p.tanggal, p.jam_mulai, p.id;

-- name: GetSiswaUntukTagihan :one
SELECT nama_siswa FROM siswa WHERE id = $1;

-- name: LockPertemuanUntukTagihan :exec
SELECT p.id
FROM pertemuan p
WHERE p.id IN (SELECT ps.pertemuan_id FROM pertemuan_siswa ps WHERE ps.id = ANY(@ids::uuid[]))
ORDER BY p.id
FOR SHARE;

-- name: GetPertemuanSiswaUntukTagihan :many
SELECT ps.id, ps.siswa_id, ps.is_hadir,
       (ps.tarif + ps.biaya_tambahan)::numeric AS jumlah,
       p.status, p.tanggal, m.nama_mapel,
       EXISTS (SELECT 1 FROM tagihan_item ti WHERE ti.pertemuan_siswa_id = ps.id) AS sudah_ditagih
FROM pertemuan_siswa ps
JOIN pertemuan p ON p.id = ps.pertemuan_id
JOIN mapel m ON m.id = p.mapel_id
WHERE ps.id = ANY(@ids::uuid[]);

-- name: AmbilNomorUrut :one
INSERT INTO nomor_urut (jenis, tanggal, terakhir)
VALUES (@jenis::varchar, CURRENT_DATE, 1)
ON CONFLICT (jenis, tanggal) DO UPDATE SET terakhir = nomor_urut.terakhir + 1
RETURNING tanggal, terakhir;

-- name: CreateTagihan :exec
INSERT INTO tagihan (id, nomor, tanggal, siswa_id, subtotal, diskon, catatan, created_by)
VALUES (@id::uuid, @nomor::varchar, @tanggal::date, @siswa_id::uuid, @subtotal::numeric, @diskon::numeric, sqlc.narg(catatan)::text, @created_by::uuid);

-- name: CreateTagihanItem :exec
INSERT INTO tagihan_item (id, tagihan_id, pertemuan_siswa_id, jumlah)
SELECT unnest(@ids::uuid[]), @tagihan_id::uuid, unnest(@pertemuan_siswa_ids::uuid[]), unnest(@jumlah::numeric[]);

-- name: GetTagihan :one
SELECT t.id, t.nomor, t.tanggal, t.status, t.siswa_id, s.nama_siswa,
       s.nama_wali, s.no_hp_wali, s.email_wali,
       t.subtotal, t.diskon, (t.subtotal - t.diskon)::numeric AS total,
       v.terbayar, v.sisa, v.status_pembayaran, t.catatan,
       t.created_by, u.nama AS nama_pembuat, t.created_at, t.updated_at
FROM tagihan t
JOIN siswa s ON s.id = t.siswa_id
JOIN v_tagihan_status v ON v.tagihan_id = t.id
LEFT JOIN users u ON u.id = t.created_by
WHERE t.id = $1;

-- name: ListPembayaranTagihan :many
SELECT pb.id, pb.tanggal_bayar, pb.jumlah, pb.catatan, pb.created_by, u.nama AS nama_pencatat, pb.created_at
FROM pembayaran_tagihan pb
LEFT JOIN users u ON u.id = pb.created_by
WHERE pb.tagihan_id = $1
ORDER BY pb.tanggal_bayar, pb.created_at, pb.id;

-- name: ListTagihanItem :many
SELECT ti.id, ti.pertemuan_siswa_id, ti.jumlah,
       p.id AS pertemuan_id, p.mapel_id, m.nama_mapel,
       p.tanggal, p.jam_mulai, p.durasi_menit,
       ps.tarif, ps.biaya_tambahan
FROM tagihan_item ti
JOIN pertemuan_siswa ps ON ps.id = ti.pertemuan_siswa_id
JOIN pertemuan p ON p.id = ps.pertemuan_id
JOIN mapel m ON m.id = p.mapel_id
WHERE ti.tagihan_id = $1
ORDER BY p.tanggal, p.jam_mulai, ti.id;

-- name: ListTagihan :many
SELECT t.id, t.nomor, t.tanggal, t.status, t.siswa_id, s.nama_siswa,
       t.subtotal, t.diskon, (t.subtotal - t.diskon)::numeric AS total,
       v.terbayar, v.sisa, v.status_pembayaran,
       (SELECT COUNT(*) FROM tagihan_item ti WHERE ti.tagihan_id = t.id) AS jumlah_item,
       t.created_at
FROM tagihan t
JOIN siswa s ON s.id = t.siswa_id
JOIN v_tagihan_status v ON v.tagihan_id = t.id
WHERE (sqlc.narg(tanggal_dari)::date IS NULL OR t.tanggal >= sqlc.narg(tanggal_dari)::date)
  AND (sqlc.narg(tanggal_sampai)::date IS NULL OR t.tanggal <= sqlc.narg(tanggal_sampai)::date)
  AND (sqlc.narg(status)::text[] IS NULL OR t.status::text = ANY(sqlc.narg(status)::text[]))
  AND (sqlc.narg(status_pembayaran)::text[] IS NULL OR v.status_pembayaran = ANY(sqlc.narg(status_pembayaran)::text[]))
  AND (sqlc.narg(siswa_id)::uuid IS NULL OR t.siswa_id = sqlc.narg(siswa_id)::uuid)
  AND (sqlc.narg(search)::text IS NULL
    OR s.nama_siswa ILIKE '%' || sqlc.narg(search)::text || '%'
    OR t.nomor ILIKE '%' || sqlc.narg(search)::text || '%')
ORDER BY
    CASE WHEN @urutan_asc::boolean THEN t.tanggal END ASC,
    CASE WHEN @urutan_asc::boolean THEN t.created_at END ASC,
    CASE WHEN NOT @urutan_asc::boolean THEN t.tanggal END DESC,
    CASE WHEN NOT @urutan_asc::boolean THEN t.created_at END DESC,
    t.id
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: CountTagihan :one
SELECT COUNT(*)
FROM tagihan t
JOIN siswa s ON s.id = t.siswa_id
JOIN v_tagihan_status v ON v.tagihan_id = t.id
WHERE (sqlc.narg(tanggal_dari)::date IS NULL OR t.tanggal >= sqlc.narg(tanggal_dari)::date)
  AND (sqlc.narg(tanggal_sampai)::date IS NULL OR t.tanggal <= sqlc.narg(tanggal_sampai)::date)
  AND (sqlc.narg(status)::text[] IS NULL OR t.status::text = ANY(sqlc.narg(status)::text[]))
  AND (sqlc.narg(status_pembayaran)::text[] IS NULL OR v.status_pembayaran = ANY(sqlc.narg(status_pembayaran)::text[]))
  AND (sqlc.narg(siswa_id)::uuid IS NULL OR t.siswa_id = sqlc.narg(siswa_id)::uuid)
  AND (sqlc.narg(search)::text IS NULL
    OR s.nama_siswa ILIKE '%' || sqlc.narg(search)::text || '%'
    OR t.nomor ILIKE '%' || sqlc.narg(search)::text || '%');

-- name: LockTagihanUntukUbah :one
SELECT t.status, t.tanggal, t.siswa_id, s.nama_siswa, t.subtotal, t.diskon
FROM tagihan t
JOIN siswa s ON s.id = t.siswa_id
WHERE t.id = $1
FOR NO KEY UPDATE OF t;

-- name: UbahStatusTagihan :exec
UPDATE tagihan SET status = @status::status_dokumen_enum WHERE id = @id::uuid;

-- name: UbahTagihan :exec
UPDATE tagihan t
SET diskon = CASE WHEN @set_diskon::boolean THEN @diskon::numeric ELSE t.diskon END,
    catatan = CASE WHEN @set_catatan::boolean THEN sqlc.narg(catatan)::text ELSE t.catatan END
WHERE t.id = @id::uuid;

-- name: HapusItemTagihan :execrows
DELETE FROM tagihan_item WHERE id = @id::uuid AND tagihan_id = @tagihan_id::uuid;

-- name: HitungItemTagihan :one
SELECT COUNT(*) AS jumlah_item, COALESCE(SUM(jumlah), 0)::numeric AS subtotal
FROM tagihan_item
WHERE tagihan_id = $1;

-- name: UbahSubtotalTagihan :exec
UPDATE tagihan SET subtotal = @subtotal::numeric WHERE id = @id::uuid;

-- name: HapusTagihan :exec
DELETE FROM tagihan WHERE id = $1;

-- name: HitungTerbayarTagihan :one
SELECT COALESCE(SUM(jumlah), 0)::numeric AS terbayar, CURRENT_DATE::date AS hari_ini
FROM pembayaran_tagihan
WHERE tagihan_id = $1;

-- name: CreatePembayaranTagihan :exec
INSERT INTO pembayaran_tagihan (id, tagihan_id, tanggal_bayar, jumlah, catatan, created_by)
VALUES (@id::uuid, @tagihan_id::uuid, @tanggal_bayar::date, @jumlah::numeric, sqlc.narg(catatan)::text, @created_by::uuid);
