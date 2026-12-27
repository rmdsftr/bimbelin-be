-- name: GetPertemuanIDSiswa :one
SELECT pertemuan_id FROM pertemuan_siswa WHERE id = $1;

-- name: LockPertemuanUntukPenilaian :one
SELECT status FROM pertemuan WHERE id = $1 FOR SHARE;

-- name: TutorTerdaftarPertemuan :one
SELECT EXISTS (
    SELECT 1 FROM pertemuan_tutor
    WHERE pertemuan_id = @pertemuan_id::uuid AND tutor_id = @tutor_id::uuid
);

-- name: ListMateriPertemuanUntukPenilaian :many
SELECT materi_id
FROM pertemuan_materi
WHERE pertemuan_id = @pertemuan_id::uuid AND materi_id = ANY(@ids::bigint[]);

-- name: GetPenilaianSiswaTutor :one
SELECT id, status FROM penilaian
WHERE pertemuan_siswa_id = @pertemuan_siswa_id::uuid AND tutor_id = @tutor_id::uuid
FOR UPDATE;

-- name: CreatePenilaian :one
INSERT INTO penilaian (id, pertemuan_siswa_id, tutor_id)
VALUES (@id::uuid, @pertemuan_siswa_id::uuid, @tutor_id::uuid)
ON CONFLICT (pertemuan_siswa_id, tutor_id) DO NOTHING
RETURNING id;

-- name: RingkasanKomponenPenilaian :one
SELECT COALESCE(MAX(urutan), 0)::smallint AS max_urutan, COUNT(*) AS jumlah
FROM komponen_penilaian
WHERE penilaian_id = $1;

-- name: GetPenilaianLengkap :one
SELECT id, pertemuan_siswa_id, tutor_id, catatan_tutor, status, created_at, updated_at
FROM penilaian
WHERE id = $1;

-- name: CreateKomponenPenilaian :exec
INSERT INTO komponen_penilaian (id, penilaian_id, urutan, materi_id, komponen)
SELECT u.id, @penilaian_id::uuid, u.urutan, u.materi_id, u.komponen
FROM (
    SELECT unnest(@ids::uuid[]) AS id,
           unnest(@urutan::smallint[]) AS urutan,
           unnest(@materi_ids::bigint[]) AS materi_id,
           unnest(@komponen::text[]) AS komponen
) AS u;

-- name: PertemuanAdaUntukPenilaian :one
SELECT EXISTS (SELECT 1 FROM pertemuan WHERE id = $1);

-- name: ListSiswaPenilaianPertemuan :many
SELECT ps.id, ps.siswa_id, s.nama_siswa, ps.is_hadir
FROM pertemuan_siswa ps
JOIN siswa s ON s.id = ps.siswa_id
WHERE ps.pertemuan_id = @pertemuan_id::uuid
  AND (sqlc.narg(pertemuan_siswa_id)::uuid IS NULL OR ps.id = sqlc.narg(pertemuan_siswa_id)::uuid)
ORDER BY LOWER(s.nama_siswa), s.id;

-- name: ListPenilaianPertemuan :many
SELECT pn.id, pn.pertemuan_siswa_id, pn.tutor_id, u.nama, pn.catatan_tutor, pn.status
FROM penilaian pn
JOIN pertemuan_siswa ps ON ps.id = pn.pertemuan_siswa_id
JOIN users u ON u.id = pn.tutor_id
WHERE ps.pertemuan_id = @pertemuan_id::uuid
  AND (sqlc.narg(pertemuan_siswa_id)::uuid IS NULL OR ps.id = sqlc.narg(pertemuan_siswa_id)::uuid)
ORDER BY pn.pertemuan_siswa_id, LOWER(u.nama), pn.id;

-- name: ListKomponenPenilaianPertemuan :many
SELECT kp.id, kp.penilaian_id, kp.urutan, kp.materi_id, mt.topik AS topik_materi, kp.komponen, kp.capaian_siswa, kp.nilai
FROM komponen_penilaian kp
JOIN materi mt ON mt.id = kp.materi_id
JOIN penilaian pn ON pn.id = kp.penilaian_id
JOIN pertemuan_siswa ps ON ps.id = pn.pertemuan_siswa_id
WHERE ps.pertemuan_id = @pertemuan_id::uuid
  AND (sqlc.narg(pertemuan_siswa_id)::uuid IS NULL OR ps.id = sqlc.narg(pertemuan_siswa_id)::uuid)
ORDER BY kp.penilaian_id, kp.urutan;

-- name: GetPenilaianUntukUbah :one
SELECT pn.tutor_id, pn.pertemuan_siswa_id, ps.pertemuan_id
FROM penilaian pn
JOIN pertemuan_siswa ps ON ps.id = pn.pertemuan_siswa_id
WHERE pn.id = $1;

-- name: LockPenilaian :one
SELECT status FROM penilaian WHERE id = $1 FOR UPDATE;

-- name: ListKomponenIDPenilaian :many
SELECT id FROM komponen_penilaian WHERE penilaian_id = $1;

-- name: HapusKomponenSelain :exec
DELETE FROM komponen_penilaian
WHERE penilaian_id = @penilaian_id::uuid AND NOT (id = ANY(@keep_ids::uuid[]));

-- name: NegasiUrutanKomponen :exec
UPDATE komponen_penilaian SET urutan = -urutan WHERE penilaian_id = $1;

-- name: UpdateUrutanKomponen :execrows
UPDATE komponen_penilaian k
SET urutan = u.ord::smallint
FROM unnest(@ids::uuid[]) WITH ORDINALITY AS u(id, ord)
WHERE k.id = u.id AND k.penilaian_id = @penilaian_id::uuid;

-- name: GetPenilaianRingkas :one
SELECT pn.id, pn.tutor_id, u.nama, pn.catatan_tutor, pn.status
FROM penilaian pn
JOIN users u ON u.id = pn.tutor_id
WHERE pn.id = $1;

-- name: ListKomponenPenilaian :many
SELECT kp.id, kp.penilaian_id, kp.urutan, kp.materi_id, mt.topik AS topik_materi, kp.komponen, kp.capaian_siswa, kp.nilai
FROM komponen_penilaian kp
JOIN materi mt ON mt.id = kp.materi_id
WHERE kp.penilaian_id = $1
ORDER BY kp.urutan;

-- name: LockPertemuanUntukIsiPenilaian :one
SELECT status FROM pertemuan WHERE id = $1 FOR NO KEY UPDATE;

-- name: IsiKomponenPenilaian :execrows
UPDATE komponen_penilaian k
SET capaian_siswa = NULLIF(u.capaian, ''),
    nilai = NULLIF(u.nilai, -1::smallint)
FROM (
    SELECT unnest(@ids::uuid[]) AS id,
           unnest(@capaian::text[]) AS capaian,
           unnest(@nilai::smallint[]) AS nilai
) AS u
WHERE k.id = u.id AND k.penilaian_id = @penilaian_id::uuid;

-- name: SimpanCatatanPenilaian :exec
UPDATE penilaian SET catatan_tutor = sqlc.narg(catatan_tutor)::text WHERE id = @id::uuid;

-- name: CariKomponenBelumDibuat :one
SELECT u.nama AS nama_tutor, s.nama_siswa
FROM pertemuan_siswa ps
JOIN pertemuan_tutor pt ON pt.pertemuan_id = ps.pertemuan_id
JOIN users u ON u.id = pt.tutor_id
JOIN siswa s ON s.id = ps.siswa_id
WHERE ps.pertemuan_id = $1
  AND NOT EXISTS (
      SELECT 1
      FROM penilaian pn
      JOIN komponen_penilaian kp ON kp.penilaian_id = pn.id
      WHERE pn.pertemuan_siswa_id = ps.id AND pn.tutor_id = pt.tutor_id
  )
ORDER BY LOWER(u.nama), u.id, LOWER(s.nama_siswa), s.id
LIMIT 1;

-- name: ListSiswaUntukAbsensi :many
SELECT ps.id, ps.siswa_id, s.nama_siswa, ps.is_hadir,
       EXISTS (SELECT 1 FROM tagihan_item ti WHERE ti.pertemuan_siswa_id = ps.id) AS sudah_ditagih,
       EXISTS (
           SELECT 1 FROM penilaian pn
           WHERE pn.pertemuan_siswa_id = ps.id
             AND (pn.status = 'final' OR pn.catatan_tutor IS NOT NULL OR EXISTS (
                 SELECT 1 FROM komponen_penilaian kp
                 WHERE kp.penilaian_id = pn.id AND (kp.nilai IS NOT NULL OR kp.capaian_siswa IS NOT NULL)
             ))
       ) AS sudah_dinilai
FROM pertemuan_siswa ps
JOIN siswa s ON s.id = ps.siswa_id
WHERE ps.pertemuan_id = $1
ORDER BY LOWER(s.nama_siswa), s.id
FOR UPDATE OF ps;

-- name: UbahKehadiranSiswaPertemuan :execrows
UPDATE pertemuan_siswa ps
SET is_hadir = u.is_hadir,
    biaya_tambahan = CASE WHEN u.is_hadir THEN ps.biaya_tambahan ELSE 0 END
FROM (
    SELECT unnest(@ids::uuid[]) AS id,
           unnest(@hadir::boolean[]) AS is_hadir
) AS u
WHERE ps.id = u.id AND ps.pertemuan_id = @pertemuan_id::uuid;

-- name: GetKehadiranUntukPenilaian :one
SELECT ps.is_hadir, p.absensi_at
FROM pertemuan_siswa ps
JOIN pertemuan p ON p.id = ps.pertemuan_id
WHERE ps.id = $1;

-- name: TandaiAbsensiPertemuan :exec
UPDATE pertemuan SET absensi_at = now() WHERE id = $1;

-- name: SiswaAdaUntukPenilaian :one
SELECT EXISTS (SELECT 1 FROM siswa WHERE id = $1);

-- name: ListPertemuanPenilaianSiswa :many
SELECT ps.id, p.id AS pertemuan_id, p.tanggal, p.jam_mulai, p.durasi_menit, p.mapel_id, m.nama_mapel,
       EXISTS (SELECT 1 FROM laporan_pertemuan lp WHERE lp.pertemuan_siswa_id = ps.id) AS sudah_dilaporkan
FROM pertemuan_siswa ps
JOIN pertemuan p ON p.id = ps.pertemuan_id
JOIN mapel m ON m.id = p.mapel_id
WHERE ps.siswa_id = @siswa_id::uuid
  AND ps.is_hadir
  AND p.status = 'selesai'
  AND EXISTS (SELECT 1 FROM penilaian pn WHERE pn.pertemuan_siswa_id = ps.id AND pn.status = 'final')
  AND (sqlc.narg(mapel_id)::bigint IS NULL OR p.mapel_id = sqlc.narg(mapel_id)::bigint)
  AND (sqlc.narg(tanggal_dari)::date IS NULL OR p.tanggal >= sqlc.narg(tanggal_dari)::date)
  AND (sqlc.narg(tanggal_sampai)::date IS NULL OR p.tanggal <= sqlc.narg(tanggal_sampai)::date)
ORDER BY
    CASE WHEN @urutan_asc::boolean THEN p.tanggal END ASC,
    CASE WHEN @urutan_asc::boolean THEN p.jam_mulai END ASC,
    CASE WHEN NOT @urutan_asc::boolean THEN p.tanggal END DESC,
    CASE WHEN NOT @urutan_asc::boolean THEN p.jam_mulai END DESC,
    ps.id
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: CountPertemuanPenilaianSiswa :one
SELECT COUNT(*)
FROM pertemuan_siswa ps
JOIN pertemuan p ON p.id = ps.pertemuan_id
WHERE ps.siswa_id = @siswa_id::uuid
  AND ps.is_hadir
  AND p.status = 'selesai'
  AND EXISTS (SELECT 1 FROM penilaian pn WHERE pn.pertemuan_siswa_id = ps.id AND pn.status = 'final')
  AND (sqlc.narg(mapel_id)::bigint IS NULL OR p.mapel_id = sqlc.narg(mapel_id)::bigint)
  AND (sqlc.narg(tanggal_dari)::date IS NULL OR p.tanggal >= sqlc.narg(tanggal_dari)::date)
  AND (sqlc.narg(tanggal_sampai)::date IS NULL OR p.tanggal <= sqlc.narg(tanggal_sampai)::date);

-- name: ListHasilPenilaianSiswa :many
SELECT pn.id, pn.pertemuan_siswa_id, pn.tutor_id, u.nama, u.nickname, pn.catatan_tutor, pn.created_at, pn.updated_at
FROM penilaian pn
JOIN users u ON u.id = pn.tutor_id
WHERE pn.pertemuan_siswa_id = ANY(@pertemuan_siswa_ids::uuid[])
  AND pn.status = 'final'
ORDER BY pn.pertemuan_siswa_id, LOWER(u.nama), pn.id;

-- name: ListKomponenHasilPenilaianSiswa :many
SELECT kp.id, kp.penilaian_id, kp.urutan, kp.materi_id, mt.topik, kp.komponen, kp.capaian_siswa, kp.nilai
FROM komponen_penilaian kp
JOIN materi mt ON mt.id = kp.materi_id
JOIN penilaian pn ON pn.id = kp.penilaian_id
JOIN pertemuan_siswa ps ON ps.id = pn.pertemuan_siswa_id
LEFT JOIN pertemuan_materi pm ON pm.pertemuan_id = ps.pertemuan_id AND pm.materi_id = kp.materi_id
WHERE pn.pertemuan_siswa_id = ANY(@pertemuan_siswa_ids::uuid[])
  AND pn.status = 'final'
ORDER BY kp.penilaian_id, pm.urutan NULLS LAST, kp.materi_id, kp.urutan;
