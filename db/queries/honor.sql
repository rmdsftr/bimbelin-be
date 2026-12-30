-- name: ListTutorCalonHonor :many
SELECT u.id, u.nama,
       COUNT(*) AS jumlah_pertemuan,
       COALESCE(SUM(pt.honor + pt.honor_tambahan), 0)::numeric AS subtotal
FROM pertemuan_tutor pt
JOIN pertemuan p ON p.id = pt.pertemuan_id
JOIN users u ON u.id = pt.tutor_id
WHERE p.status = 'selesai'
  AND pt.honor IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM honor_item hi WHERE hi.pertemuan_tutor_id = pt.id)
  AND (sqlc.narg(search)::text IS NULL OR u.nama ILIKE '%' || sqlc.narg(search)::text || '%')
GROUP BY u.id, u.nama
ORDER BY LOWER(u.nama), u.id
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: CountTutorCalonHonor :one
SELECT COUNT(DISTINCT pt.tutor_id)
FROM pertemuan_tutor pt
JOIN pertemuan p ON p.id = pt.pertemuan_id
JOIN users u ON u.id = pt.tutor_id
WHERE p.status = 'selesai'
  AND pt.honor IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM honor_item hi WHERE hi.pertemuan_tutor_id = pt.id)
  AND (sqlc.narg(search)::text IS NULL OR u.nama ILIKE '%' || sqlc.narg(search)::text || '%');

-- name: ListCalonHonorByTutor :many
SELECT pt.id, pt.tutor_id, p.id AS pertemuan_id,
       p.mapel_id, m.nama_mapel,
       p.tanggal, p.jam_mulai, p.durasi_menit,
       pt.honor::numeric AS honor, pt.honor_tambahan,
       (pt.honor + pt.honor_tambahan)::numeric AS jumlah
FROM pertemuan_tutor pt
JOIN pertemuan p ON p.id = pt.pertemuan_id
JOIN mapel m ON m.id = p.mapel_id
WHERE pt.tutor_id = ANY(@tutor_ids::uuid[])
  AND p.status = 'selesai'
  AND pt.honor IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM honor_item hi WHERE hi.pertemuan_tutor_id = pt.id)
ORDER BY pt.tutor_id, p.tanggal, p.jam_mulai, p.id;

-- name: ListHonor :many
SELECT h.id, h.nomor, h.tanggal, h.status, h.tutor_id, u.nama,
       h.subtotal, h.penyesuaian, (h.subtotal + h.penyesuaian)::numeric AS total,
       v.terbayar, v.sisa, v.status_pembayaran,
       (SELECT COUNT(*) FROM honor_item hi WHERE hi.honor_id = h.id) AS jumlah_item,
       h.created_at
FROM honor h
JOIN users u ON u.id = h.tutor_id
JOIN v_honor_status v ON v.honor_id = h.id
WHERE (sqlc.narg(tanggal_dari)::date IS NULL OR h.tanggal >= sqlc.narg(tanggal_dari)::date)
  AND (sqlc.narg(tanggal_sampai)::date IS NULL OR h.tanggal <= sqlc.narg(tanggal_sampai)::date)
  AND (sqlc.narg(status)::text[] IS NULL OR h.status::text = ANY(sqlc.narg(status)::text[]))
  AND (sqlc.narg(status_pembayaran)::text[] IS NULL OR v.status_pembayaran = ANY(sqlc.narg(status_pembayaran)::text[]))
  AND (sqlc.narg(tutor_id)::uuid IS NULL OR h.tutor_id = sqlc.narg(tutor_id)::uuid)
  AND (sqlc.narg(search)::text IS NULL
    OR u.nama ILIKE '%' || sqlc.narg(search)::text || '%'
    OR h.nomor ILIKE '%' || sqlc.narg(search)::text || '%')
ORDER BY
    CASE WHEN @urutan_asc::boolean THEN h.tanggal END ASC,
    CASE WHEN @urutan_asc::boolean THEN h.created_at END ASC,
    CASE WHEN NOT @urutan_asc::boolean THEN h.tanggal END DESC,
    CASE WHEN NOT @urutan_asc::boolean THEN h.created_at END DESC,
    h.id
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: CountHonor :one
SELECT COUNT(*)
FROM honor h
JOIN users u ON u.id = h.tutor_id
JOIN v_honor_status v ON v.honor_id = h.id
WHERE (sqlc.narg(tanggal_dari)::date IS NULL OR h.tanggal >= sqlc.narg(tanggal_dari)::date)
  AND (sqlc.narg(tanggal_sampai)::date IS NULL OR h.tanggal <= sqlc.narg(tanggal_sampai)::date)
  AND (sqlc.narg(status)::text[] IS NULL OR h.status::text = ANY(sqlc.narg(status)::text[]))
  AND (sqlc.narg(status_pembayaran)::text[] IS NULL OR v.status_pembayaran = ANY(sqlc.narg(status_pembayaran)::text[]))
  AND (sqlc.narg(tutor_id)::uuid IS NULL OR h.tutor_id = sqlc.narg(tutor_id)::uuid)
  AND (sqlc.narg(search)::text IS NULL
    OR u.nama ILIKE '%' || sqlc.narg(search)::text || '%'
    OR h.nomor ILIKE '%' || sqlc.narg(search)::text || '%');

-- name: GetTutorUntukHonor :one
SELECT nama FROM users WHERE id = $1;

-- name: LockPertemuanUntukHonor :exec
SELECT p.id
FROM pertemuan p
WHERE p.id IN (SELECT pt.pertemuan_id FROM pertemuan_tutor pt WHERE pt.id = ANY(@ids::uuid[]))
ORDER BY p.id
FOR SHARE;

-- name: GetPertemuanTutorUntukHonor :many
SELECT pt.id, pt.tutor_id,
       (pt.honor IS NULL)::boolean AS honor_kosong,
       COALESCE(pt.honor + pt.honor_tambahan, 0)::numeric AS jumlah,
       p.status, p.tanggal, m.nama_mapel,
       EXISTS (SELECT 1 FROM honor_item hi WHERE hi.pertemuan_tutor_id = pt.id) AS sudah_diproses
FROM pertemuan_tutor pt
JOIN pertemuan p ON p.id = pt.pertemuan_id
JOIN mapel m ON m.id = p.mapel_id
WHERE pt.id = ANY(@ids::uuid[]);

-- name: CreateHonor :exec
INSERT INTO honor (id, nomor, tanggal, tutor_id, role_tutor, subtotal, penyesuaian, catatan, created_by)
VALUES (@id::uuid, @nomor::varchar, @tanggal::date, @tutor_id::uuid, (SELECT u.role FROM users u WHERE u.id = @tutor_id::uuid), @subtotal::numeric, @penyesuaian::numeric, sqlc.narg(catatan)::text, @created_by::uuid);

-- name: CreateHonorItem :exec
INSERT INTO honor_item (id, honor_id, pertemuan_tutor_id, jumlah)
SELECT unnest(@ids::uuid[]), @honor_id::uuid, unnest(@pertemuan_tutor_ids::uuid[]), unnest(@jumlah::numeric[]);

-- name: GetHonor :one
SELECT h.id, h.nomor, h.tanggal, h.status, h.tutor_id, u.nama AS nama_tutor,
       u.no_hp, u.nama_bank, u.no_rekening,
       h.subtotal, h.penyesuaian, (h.subtotal + h.penyesuaian)::numeric AS total,
       v.terbayar, v.sisa, v.status_pembayaran, h.catatan,
       h.created_by, pb.nama AS nama_pembuat, h.created_at, h.updated_at
FROM honor h
JOIN users u ON u.id = h.tutor_id
JOIN v_honor_status v ON v.honor_id = h.id
LEFT JOIN users pb ON pb.id = h.created_by
WHERE h.id = $1;

-- name: ListHonorItem :many
SELECT hi.id, hi.pertemuan_tutor_id, hi.jumlah,
       p.id AS pertemuan_id, p.mapel_id, m.nama_mapel,
       p.tanggal, p.jam_mulai, p.durasi_menit,
       pt.honor::numeric AS honor, pt.honor_tambahan
FROM honor_item hi
JOIN pertemuan_tutor pt ON pt.id = hi.pertemuan_tutor_id
JOIN pertemuan p ON p.id = pt.pertemuan_id
JOIN mapel m ON m.id = p.mapel_id
WHERE hi.honor_id = $1
ORDER BY p.tanggal, p.jam_mulai, hi.id;

-- name: ListPembayaranHonor :many
SELECT pb.id, pb.tanggal_bayar, pb.jumlah, pb.catatan, pb.bukti_path, pb.created_by, u.nama AS nama_pencatat, pb.created_at
FROM pembayaran_honor pb
LEFT JOIN users u ON u.id = pb.created_by
WHERE pb.honor_id = $1
ORDER BY pb.tanggal_bayar, pb.created_at, pb.id;

-- name: LockHonorUntukUbah :one
SELECT h.status, h.tanggal, h.tutor_id, u.nama AS nama_tutor, h.subtotal, h.penyesuaian,
       u.nickname, u.email, u.role, u.is_active
FROM honor h
JOIN users u ON u.id = h.tutor_id
WHERE h.id = $1
FOR NO KEY UPDATE OF h;

-- name: UbahStatusHonor :exec
UPDATE honor SET status = @status::status_dokumen_enum WHERE id = @id::uuid;

-- name: UbahHonor :exec
UPDATE honor h
SET penyesuaian = CASE WHEN @set_penyesuaian::boolean THEN @penyesuaian::numeric ELSE h.penyesuaian END,
    catatan = CASE WHEN @set_catatan::boolean THEN sqlc.narg(catatan)::text ELSE h.catatan END
WHERE h.id = @id::uuid;

-- name: HapusItemHonor :execrows
DELETE FROM honor_item WHERE id = @id::uuid AND honor_id = @honor_id::uuid;

-- name: HitungItemHonor :one
SELECT COUNT(*) AS jumlah_item, COALESCE(SUM(jumlah), 0)::numeric AS subtotal
FROM honor_item
WHERE honor_id = $1;

-- name: UbahSubtotalHonor :exec
UPDATE honor SET subtotal = @subtotal::numeric WHERE id = @id::uuid;

-- name: HapusHonor :exec
DELETE FROM honor WHERE id = $1;

-- name: HitungTerbayarHonor :one
SELECT COALESCE(SUM(jumlah), 0)::numeric AS terbayar, CURRENT_DATE::date AS hari_ini
FROM pembayaran_honor
WHERE honor_id = $1;

-- name: CreatePembayaranHonor :exec
INSERT INTO pembayaran_honor (id, honor_id, tanggal_bayar, jumlah, catatan, bukti_path, created_by)
VALUES (@id::uuid, @honor_id::uuid, @tanggal_bayar::date, @jumlah::numeric, sqlc.narg(catatan)::text, sqlc.narg(bukti_path)::text, @created_by::uuid);
