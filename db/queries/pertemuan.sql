-- name: GetMapelUntukPertemuan :one
SELECT nama_mapel, is_active FROM mapel WHERE id = $1 FOR SHARE;

-- name: LockTutorPertemuan :many
SELECT u.id, u.nama
FROM users u
JOIN mapel_tutor tm ON tm.user_id = u.id AND tm.mapel_id = @mapel_id::bigint
WHERE u.id = ANY(@ids::uuid[]) AND u.is_active
ORDER BY u.id
FOR NO KEY UPDATE OF u;

-- name: LockSiswaPertemuan :many
SELECT s.id, s.nama_siswa, s.is_active, ts.tarif
FROM siswa s
LEFT JOIN tarif_siswa ts ON ts.siswa_id = s.id AND ts.jenjang_id = s.jenjang_id AND ts.mapel_id = @mapel_id::bigint
WHERE s.id = ANY(@ids::uuid[])
ORDER BY s.id
FOR NO KEY UPDATE OF s;

-- name: ListSiswaDiajar :many
SELECT siswa_id FROM siswa_tutor
WHERE tutor_id = @tutor_id::uuid AND mapel_id = @mapel_id::bigint AND siswa_id = ANY(@ids::uuid[]);

-- name: LockTutorTerdaftarPertemuan :many
SELECT u.id
FROM users u
JOIN pertemuan_tutor pt ON pt.tutor_id = u.id
WHERE pt.pertemuan_id = @pertemuan_id::uuid
ORDER BY u.id
FOR NO KEY UPDATE OF u;

-- name: LockSiswaTerdaftarPertemuan :many
SELECT s.id
FROM siswa s
JOIN pertemuan_siswa ps ON ps.siswa_id = s.id
WHERE ps.pertemuan_id = @pertemuan_id::uuid
ORDER BY s.id
FOR NO KEY UPDATE OF s;

-- name: CariBentrokTutor :one
SELECT u.nama, p.jam_mulai, p.durasi_menit
FROM pertemuan_tutor pt
JOIN pertemuan p ON p.id = pt.pertemuan_id
JOIN users u ON u.id = pt.tutor_id
WHERE pt.tutor_id = ANY(@ids::uuid[])
  AND p.id <> @kecuali::uuid
  AND p.tanggal = @tanggal::date
  AND p.status <> 'batal'
  AND (EXTRACT(EPOCH FROM p.jam_mulai)::int / 60) < @selesai_menit::int
  AND (EXTRACT(EPOCH FROM p.jam_mulai)::int / 60) + p.durasi_menit > @mulai_menit::int
ORDER BY p.jam_mulai, LOWER(u.nama)
LIMIT 1;

-- name: CariBentrokSiswa :one
SELECT s.nama_siswa AS nama, p.jam_mulai, p.durasi_menit
FROM pertemuan_siswa ps
JOIN pertemuan p ON p.id = ps.pertemuan_id
JOIN siswa s ON s.id = ps.siswa_id
WHERE ps.siswa_id = ANY(@ids::uuid[])
  AND p.id <> @kecuali::uuid
  AND p.tanggal = @tanggal::date
  AND p.status <> 'batal'
  AND (EXTRACT(EPOCH FROM p.jam_mulai)::int / 60) < @selesai_menit::int
  AND (EXTRACT(EPOCH FROM p.jam_mulai)::int / 60) + p.durasi_menit > @mulai_menit::int
ORDER BY p.jam_mulai, LOWER(s.nama_siswa)
LIMIT 1;

-- name: CreatePertemuan :one
INSERT INTO pertemuan (id, mapel_id, tanggal, jam_mulai, durasi_menit, lokasi, catatan, created_by, total_pertemuan, bagi_hasil_tutor)
VALUES (@id, @mapel_id, @tanggal, @jam_mulai, @durasi_menit, @lokasi::varchar, sqlc.narg(catatan), @created_by::uuid, @total_pertemuan::numeric, sqlc.narg(bagi_hasil_tutor)::numeric)
RETURNING status, created_at, bagi_hasil_owner;

-- name: CreatePertemuanSiswa :exec
INSERT INTO pertemuan_siswa (id, pertemuan_id, siswa_id, tarif)
SELECT unnest(@ids::uuid[]), @pertemuan_id::uuid, unnest(@siswa_ids::uuid[]), unnest(@tarif::numeric[]);

-- name: CreatePertemuanTutor :exec
INSERT INTO pertemuan_tutor (id, pertemuan_id, tutor_id, honor)
SELECT t.id, @pertemuan_id::uuid, t.tutor_id, CASE WHEN t.honor_terisi THEN t.honor END
FROM (
    SELECT unnest(@ids::uuid[]) AS id,
           unnest(@tutor_ids::uuid[]) AS tutor_id,
           unnest(@honor::numeric[]) AS honor,
           unnest(@honor_terisi::boolean[]) AS honor_terisi
) AS t;

-- name: ListPertemuan :many
SELECT p.id, p.status, p.catatan, p.mapel_id, m.nama_mapel, p.lokasi, p.tanggal, p.jam_mulai, p.durasi_menit
FROM pertemuan p
JOIN mapel m ON m.id = p.mapel_id
WHERE (sqlc.narg(tanggal_dari)::date IS NULL OR p.tanggal >= sqlc.narg(tanggal_dari)::date)
  AND (sqlc.narg(tanggal_sampai)::date IS NULL OR p.tanggal <= sqlc.narg(tanggal_sampai)::date)
  AND (sqlc.narg(status)::text[] IS NULL OR p.status::text = ANY(sqlc.narg(status)::text[]))
  AND (sqlc.narg(mapel_id)::bigint IS NULL OR p.mapel_id = sqlc.narg(mapel_id)::bigint)
  AND (NOT @honor_kosong::boolean OR (p.bagi_hasil_tutor IS NULL AND p.status <> 'batal'))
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

-- name: CountPertemuan :one
SELECT COUNT(*)
FROM pertemuan p
JOIN mapel m ON m.id = p.mapel_id
WHERE (sqlc.narg(tanggal_dari)::date IS NULL OR p.tanggal >= sqlc.narg(tanggal_dari)::date)
  AND (sqlc.narg(tanggal_sampai)::date IS NULL OR p.tanggal <= sqlc.narg(tanggal_sampai)::date)
  AND (sqlc.narg(status)::text[] IS NULL OR p.status::text = ANY(sqlc.narg(status)::text[]))
  AND (sqlc.narg(mapel_id)::bigint IS NULL OR p.mapel_id = sqlc.narg(mapel_id)::bigint)
  AND (NOT @honor_kosong::boolean OR (p.bagi_hasil_tutor IS NULL AND p.status <> 'batal'))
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

-- name: ListTutorByPertemuan :many
SELECT pt.pertemuan_id, u.id, u.nama
FROM pertemuan_tutor pt
JOIN users u ON u.id = pt.tutor_id
WHERE pt.pertemuan_id = ANY(@ids::uuid[])
ORDER BY pt.pertemuan_id, LOWER(u.nama), u.id;

-- name: ListSiswaByPertemuan :many
SELECT ps.pertemuan_id, s.id, s.nama_siswa
FROM pertemuan_siswa ps
JOIN siswa s ON s.id = ps.siswa_id
WHERE ps.pertemuan_id = ANY(@ids::uuid[])
ORDER BY ps.pertemuan_id, LOWER(s.nama_siswa), s.id;

-- name: GetPertemuan :one
SELECT p.id, p.mapel_id, m.nama_mapel, p.tanggal, p.jam_mulai, p.durasi_menit, p.status, p.lokasi, p.catatan,
       p.total_pertemuan, p.bagi_hasil_tutor, p.bagi_hasil_owner,
       p.created_by, u.nama AS nama_pembuat, p.updated_at
FROM pertemuan p
JOIN mapel m ON m.id = p.mapel_id
LEFT JOIN users u ON u.id = p.created_by
WHERE p.id = @id::uuid;

-- name: GetProgresPertemuan :one
SELECT p.absensi_at,
       EXISTS (SELECT 1 FROM pertemuan_materi pm WHERE pm.pertemuan_id = p.id) AS ada_materi,
       (SELECT COUNT(*)
        FROM pertemuan_siswa ps
        JOIN pertemuan_tutor pt ON pt.pertemuan_id = ps.pertemuan_id
        WHERE ps.pertemuan_id = p.id AND ps.is_hadir) AS total_penilaian,
       (SELECT COUNT(*)
        FROM penilaian pn
        JOIN pertemuan_siswa ps ON ps.id = pn.pertemuan_siswa_id
        JOIN pertemuan_tutor pt ON pt.pertemuan_id = ps.pertemuan_id AND pt.tutor_id = pn.tutor_id
        WHERE ps.pertemuan_id = p.id AND ps.is_hadir
          AND EXISTS (SELECT 1 FROM komponen_penilaian kp WHERE kp.penilaian_id = pn.id)) AS sudah_komponen,
       (SELECT COUNT(*)
        FROM penilaian pn
        JOIN pertemuan_siswa ps ON ps.id = pn.pertemuan_siswa_id
        JOIN pertemuan_tutor pt ON pt.pertemuan_id = ps.pertemuan_id AND pt.tutor_id = pn.tutor_id
        WHERE ps.pertemuan_id = p.id AND ps.is_hadir
          AND EXISTS (SELECT 1 FROM komponen_penilaian kp WHERE kp.penilaian_id = pn.id)
          AND NOT EXISTS (SELECT 1 FROM komponen_penilaian kp WHERE kp.penilaian_id = pn.id AND kp.nilai IS NULL)) AS sudah_dinilai,
       (SELECT COUNT(*) FROM dokumentasi_pertemuan d WHERE d.pertemuan_id = p.id) AS jumlah_dokumentasi
FROM pertemuan p
WHERE p.id = $1;

-- name: ListSiswaDetailPertemuan :many
SELECT ps.id, ps.siswa_id, s.nama_siswa, s.jenjang_id, ps.is_hadir, ps.durasi_tambahan, ps.tarif, ps.biaya_tambahan, ps.catatan
FROM pertemuan_siswa ps
JOIN siswa s ON s.id = ps.siswa_id
WHERE ps.pertemuan_id = $1
ORDER BY LOWER(s.nama_siswa), s.id;

-- name: ListTutorDetailPertemuan :many
SELECT pt.id, pt.tutor_id, u.nama, pt.honor, pt.honor_tambahan, pt.total_honor
FROM pertemuan_tutor pt
JOIN users u ON u.id = pt.tutor_id
WHERE pt.pertemuan_id = $1
ORDER BY LOWER(u.nama), u.id;

-- name: ListMateriDetailPertemuan :many
SELECT pm.materi_id, mt.topik, mt.deskripsi, pm.urutan
FROM pertemuan_materi pm
JOIN materi mt ON mt.id = pm.materi_id
WHERE pm.pertemuan_id = $1
ORDER BY pm.urutan;

-- name: LockPertemuanUntukMateri :one
SELECT p.mapel_id, p.status
FROM pertemuan p
WHERE p.id = @id::uuid
FOR NO KEY UPDATE OF p;

-- name: ListMateriUntukPertemuan :many
SELECT mt.id, mt.topik, mt.is_active,
       EXISTS (
           SELECT 1 FROM pertemuan_materi pm
           WHERE pm.pertemuan_id = @pertemuan_id::uuid AND pm.materi_id = mt.id
       ) AS sudah_terpasang
FROM materi mt
WHERE mt.id = ANY(@ids::bigint[]) AND mt.mapel_id = @mapel_id::bigint;

-- name: MateriDipakaiPenilaianPertemuan :one
SELECT mt.topik
FROM komponen_penilaian kp
JOIN penilaian pn ON pn.id = kp.penilaian_id
JOIN pertemuan_siswa ps ON ps.id = pn.pertemuan_siswa_id
JOIN materi mt ON mt.id = kp.materi_id
WHERE ps.pertemuan_id = @pertemuan_id::uuid
  AND NOT (kp.materi_id = ANY(@materi_ids::bigint[]))
ORDER BY LOWER(mt.topik)
LIMIT 1;

-- name: HapusMateriPertemuan :exec
DELETE FROM pertemuan_materi WHERE pertemuan_id = $1;

-- name: TambahMateriPertemuan :exec
INSERT INTO pertemuan_materi (pertemuan_id, materi_id, mapel_id, urutan)
SELECT @pertemuan_id::uuid, unnest(@materi_ids::bigint[]), @mapel_id::bigint, unnest(@urutan::smallint[]);

-- name: LockPertemuanUntukUbah :one
SELECT mapel_id, status, tanggal, jam_mulai, durasi_menit, total_pertemuan, catatan
FROM pertemuan
WHERE id = $1
FOR NO KEY UPDATE;

-- name: ListSiswaIDPertemuan :many
SELECT siswa_id FROM pertemuan_siswa WHERE pertemuan_id = $1;

-- name: ListTutorIDPertemuan :many
SELECT tutor_id FROM pertemuan_tutor WHERE pertemuan_id = $1;

-- name: ListPenerimaEmailPertemuan :many
SELECT u.id, u.nickname, u.email, u.role
FROM pertemuan_tutor pt
JOIN users u ON u.id = pt.tutor_id
WHERE pt.pertemuan_id = $1 AND u.is_active
ORDER BY LOWER(u.nama), u.id;

-- name: ListNicknameSiswaPertemuan :many
SELECT s.nickname
FROM pertemuan_siswa ps
JOIN siswa s ON s.id = ps.siswa_id
WHERE ps.pertemuan_id = $1
ORDER BY LOWER(s.nickname), s.id;

-- name: HitungRingkasanPertemuan :exec
UPDATE pertemuan p SET
    total_pertemuan  = COALESCE((SELECT SUM(ps.tarif + ps.biaya_tambahan) FROM pertemuan_siswa ps WHERE ps.pertemuan_id = p.id AND ps.is_hadir), 0),
    bagi_hasil_tutor = (SELECT CASE WHEN COUNT(pt.honor) = COUNT(*) THEN COALESCE(SUM(pt.total_honor), 0) END FROM pertemuan_tutor pt WHERE pt.pertemuan_id = p.id)
WHERE p.id = @id::uuid;

-- name: UbahPertemuan :exec
UPDATE pertemuan p
SET tanggal = @tanggal::date,
    jam_mulai = @jam_mulai::time,
    durasi_menit = @durasi_menit::smallint,
    lokasi = COALESCE(sqlc.narg(lokasi)::varchar, p.lokasi),
    catatan = CASE WHEN @set_catatan::boolean THEN sqlc.narg(catatan)::text ELSE p.catatan END
WHERE p.id = @id::uuid;

-- name: GetPertemuanSiswaUntukHapus :one
SELECT ps.id, s.nama_siswa,
       EXISTS (SELECT 1 FROM tagihan_item ti WHERE ti.pertemuan_siswa_id = ps.id) AS sudah_ditagih,
       EXISTS (
           SELECT 1 FROM penilaian pn
           WHERE pn.pertemuan_siswa_id = ps.id
             AND (pn.status = 'final' OR pn.catatan_tutor IS NOT NULL OR EXISTS (
                 SELECT 1 FROM komponen_penilaian kp
                 WHERE kp.penilaian_id = pn.id AND (kp.nilai IS NOT NULL OR kp.capaian_siswa IS NOT NULL)
             ))
       ) AS sudah_dinilai,
       (SELECT COUNT(*) FROM pertemuan_siswa x WHERE x.pertemuan_id = ps.pertemuan_id) AS jumlah_siswa
FROM pertemuan_siswa ps
JOIN siswa s ON s.id = ps.siswa_id
WHERE ps.pertemuan_id = @pertemuan_id::uuid AND ps.siswa_id = @siswa_id::uuid
FOR UPDATE OF ps;

-- name: HapusPertemuanSiswa :exec
DELETE FROM pertemuan_siswa WHERE id = $1;

-- name: GetPertemuanSiswaUntukUbah :one
SELECT ps.id, s.nama_siswa, ps.tarif, ps.is_hadir, ps.biaya_tambahan, ps.catatan,
       EXISTS (SELECT 1 FROM tagihan_item ti WHERE ti.pertemuan_siswa_id = ps.id) AS sudah_ditagih
FROM pertemuan_siswa ps
JOIN siswa s ON s.id = ps.siswa_id
WHERE ps.pertemuan_id = @pertemuan_id::uuid AND ps.siswa_id = @siswa_id::uuid
FOR UPDATE OF ps;

-- name: UbahPertemuanSiswa :exec
UPDATE pertemuan_siswa ps
SET biaya_tambahan = CASE WHEN @set_biaya_tambahan::boolean THEN @biaya_tambahan::numeric ELSE ps.biaya_tambahan END,
    catatan = CASE WHEN @set_catatan::boolean THEN sqlc.narg(catatan)::text ELSE ps.catatan END
WHERE ps.id = @id::uuid;

-- name: GetPertemuanTutorUntukUbah :one
SELECT pt.id, u.nama, pt.honor, pt.honor_tambahan, p.total_pertemuan,
       EXISTS (SELECT 1 FROM honor_item hi WHERE hi.pertemuan_tutor_id = pt.id) AS sudah_diproses,
       (SELECT COALESCE(SUM(x.total_honor), 0) FROM pertemuan_tutor x WHERE x.pertemuan_id = pt.pertemuan_id AND x.id <> pt.id)::numeric AS total_honor_lain
FROM pertemuan_tutor pt
JOIN pertemuan p ON p.id = pt.pertemuan_id
JOIN users u ON u.id = pt.tutor_id
WHERE pt.pertemuan_id = @pertemuan_id::uuid AND pt.tutor_id = @tutor_id::uuid
FOR UPDATE OF pt;

-- name: JumlahHonorPertemuan :one
SELECT COALESCE(SUM(total_honor), 0)::numeric AS jumlah
FROM pertemuan_tutor
WHERE pertemuan_id = $1;

-- name: UbahPertemuanTutor :exec
UPDATE pertemuan_tutor pt
SET honor = CASE WHEN @set_honor::boolean THEN sqlc.narg(honor)::numeric ELSE pt.honor END,
    honor_tambahan = CASE WHEN @set_honor_tambahan::boolean THEN @honor_tambahan::numeric ELSE pt.honor_tambahan END
WHERE pt.id = @id::uuid;

-- name: GetPertemuanTutorUntukHapus :one
SELECT pt.id, u.nama,
       EXISTS (SELECT 1 FROM honor_item hi WHERE hi.pertemuan_tutor_id = pt.id) AS sudah_diproses,
       EXISTS (
           SELECT 1 FROM penilaian pn
           JOIN pertemuan_siswa ps ON ps.id = pn.pertemuan_siswa_id
           WHERE ps.pertemuan_id = pt.pertemuan_id AND pn.tutor_id = pt.tutor_id
             AND (pn.status = 'final' OR pn.catatan_tutor IS NOT NULL OR EXISTS (
                 SELECT 1 FROM komponen_penilaian kp
                 WHERE kp.penilaian_id = pn.id AND (kp.nilai IS NOT NULL OR kp.capaian_siswa IS NOT NULL)
             ))
       ) AS sudah_menilai,
       (SELECT COUNT(*) FROM pertemuan_tutor x WHERE x.pertemuan_id = pt.pertemuan_id) AS jumlah_tutor
FROM pertemuan_tutor pt
JOIN users u ON u.id = pt.tutor_id
WHERE pt.pertemuan_id = @pertemuan_id::uuid AND pt.tutor_id = @tutor_id::uuid
FOR UPDATE OF pt;

-- name: HapusPenilaianTutorPertemuan :exec
DELETE FROM penilaian pn
USING pertemuan_siswa ps
WHERE ps.id = pn.pertemuan_siswa_id
  AND ps.pertemuan_id = @pertemuan_id::uuid
  AND pn.tutor_id = @tutor_id::uuid;

-- name: HapusPertemuanTutor :exec
DELETE FROM pertemuan_tutor WHERE id = $1;

-- name: UbahStatusPertemuan :exec
UPDATE pertemuan SET status = @status::status_pertemuan_enum WHERE id = @id::uuid;

-- name: CariSiswaDinilaiPertemuan :one
SELECT s.nama_siswa
FROM pertemuan_siswa ps
JOIN siswa s ON s.id = ps.siswa_id
WHERE ps.pertemuan_id = @pertemuan_id::uuid
  AND EXISTS (
      SELECT 1 FROM penilaian pn
      WHERE pn.pertemuan_siswa_id = ps.id
        AND (pn.status = 'final' OR pn.catatan_tutor IS NOT NULL OR EXISTS (
            SELECT 1 FROM komponen_penilaian kp
            WHERE kp.penilaian_id = pn.id AND (kp.nilai IS NOT NULL OR kp.capaian_siswa IS NOT NULL)
        ))
  )
ORDER BY LOWER(s.nama_siswa), s.id
LIMIT 1;

-- name: HapusPertemuan :exec
DELETE FROM pertemuan WHERE id = $1;

-- name: FinalkanPenilaianPertemuan :exec
UPDATE penilaian pn SET status = 'final'
FROM pertemuan_siswa ps
WHERE ps.id = pn.pertemuan_siswa_id
  AND ps.pertemuan_id = @pertemuan_id::uuid
  AND pn.status = 'draft';

-- name: CreateDokumentasiPertemuan :exec
INSERT INTO dokumentasi_pertemuan (id, pertemuan_id, file_path, keterangan, uploaded_by)
SELECT u.id, @pertemuan_id::uuid, u.file_path, NULLIF(u.keterangan, ''), @uploaded_by::uuid
FROM (
    SELECT unnest(@ids::uuid[]) AS id,
           unnest(@file_paths::text[]) AS file_path,
           unnest(@keterangan::text[]) AS keterangan
) AS u;

-- name: ListDokumentasiPertemuan :many
SELECT d.id, d.file_path, d.keterangan, d.uploaded_by, u.nama AS nama_pengunggah, d.created_at
FROM dokumentasi_pertemuan d
JOIN users u ON u.id = d.uploaded_by
WHERE d.pertemuan_id = $1
ORDER BY d.created_at, d.id;

-- name: HitungDokumentasiPertemuan :one
SELECT COUNT(*) FROM dokumentasi_pertemuan WHERE pertemuan_id = $1;

-- name: GetDokumentasiUntukHapus :one
SELECT id, file_path, uploaded_by
FROM dokumentasi_pertemuan
WHERE id = @id::uuid AND pertemuan_id = @pertemuan_id::uuid;

-- name: HapusDokumentasi :exec
DELETE FROM dokumentasi_pertemuan WHERE id = $1;

-- name: HapusSemuaDokumentasiPertemuan :many
DELETE FROM dokumentasi_pertemuan WHERE pertemuan_id = $1 RETURNING file_path;

-- name: CariKeuanganPertemuan :one
SELECT
    COALESCE((
        SELECT s.nama_siswa
        FROM pertemuan_siswa ps
        JOIN siswa s ON s.id = ps.siswa_id
        WHERE ps.pertemuan_id = @pertemuan_id::uuid
          AND EXISTS (SELECT 1 FROM tagihan_item ti WHERE ti.pertemuan_siswa_id = ps.id)
        ORDER BY LOWER(s.nama_siswa)
        LIMIT 1
    ), '')::text AS siswa_ditagih,
    COALESCE((
        SELECT u.nama
        FROM pertemuan_tutor pt
        JOIN users u ON u.id = pt.tutor_id
        WHERE pt.pertemuan_id = @pertemuan_id::uuid
          AND EXISTS (SELECT 1 FROM honor_item hi WHERE hi.pertemuan_tutor_id = pt.id)
        ORDER BY LOWER(u.nama)
        LIMIT 1
    ), '')::text AS tutor_honor_diproses;
