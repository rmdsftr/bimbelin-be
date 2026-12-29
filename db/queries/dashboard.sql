-- name: DashboardRingkasan :one
SELECT
    COUNT(*) FILTER (WHERE p.tanggal = @hari_ini::date AND p.status <> 'batal') AS jadwal_hari_ini,
    COUNT(*) FILTER (WHERE p.tanggal > @hari_ini::date AND p.status = 'terjadwal') AS jadwal_mendatang,
    COUNT(*) FILTER (WHERE p.tanggal >= @awal_bulan::date AND p.tanggal < @awal_bulan_depan::date AND p.status = 'selesai') AS pertemuan_selesai_bulan_ini
FROM pertemuan p
WHERE p.tanggal >= @awal_bulan::date
  AND (sqlc.narg(tutor_id)::uuid IS NULL OR EXISTS (
      SELECT 1 FROM pertemuan_tutor pt
      WHERE pt.pertemuan_id = p.id AND pt.tutor_id = sqlc.narg(tutor_id)::uuid
  ));

-- name: DashboardJadwal :many
SELECT p.id, p.tanggal, p.jam_mulai, p.durasi_menit, p.lokasi, p.status
FROM pertemuan p
WHERE (p.tanggal = @hari_ini::date AND p.status <> 'batal'
       AND (sqlc.narg(tutor_id)::uuid IS NULL OR EXISTS (
           SELECT 1 FROM pertemuan_tutor pt
           WHERE pt.pertemuan_id = p.id AND pt.tutor_id = sqlc.narg(tutor_id)::uuid
       )))
   OR p.id IN (
       SELECT m.id
       FROM pertemuan m
       WHERE m.tanggal > @hari_ini::date AND m.status = 'terjadwal'
         AND (sqlc.narg(tutor_id)::uuid IS NULL OR EXISTS (
             SELECT 1 FROM pertemuan_tutor pt
             WHERE pt.pertemuan_id = m.id AND pt.tutor_id = sqlc.narg(tutor_id)::uuid
         ))
       ORDER BY m.tanggal, m.jam_mulai, m.id
       LIMIT @maks_mendatang::int
   )
ORDER BY p.tanggal, p.jam_mulai, p.id;

-- name: DashboardTindakLanjut :one
SELECT
    (SELECT COUNT(*) FROM pertemuan p
     WHERE p.status = 'terjadwal' AND p.tanggal < @hari_ini::date) AS pertemuan_belum_selesai,
    (SELECT COUNT(DISTINCT ps.pertemuan_id)
     FROM pertemuan_siswa ps
     JOIN pertemuan p ON p.id = ps.pertemuan_id
     WHERE p.status = 'selesai'
       AND ps.is_hadir
       AND NOT EXISTS (SELECT 1 FROM tagihan_item ti WHERE ti.pertemuan_siswa_id = ps.id)) AS pertemuan_belum_ditagih,
    (SELECT COUNT(*) FROM pertemuan p
     WHERE p.status <> 'batal' AND p.bagi_hasil_tutor IS NULL) AS honor_belum_diisi,
    (SELECT COUNT(DISTINCT pt.pertemuan_id)
     FROM pertemuan_tutor pt
     JOIN pertemuan p ON p.id = pt.pertemuan_id
     WHERE p.status = 'selesai'
       AND pt.honor IS NOT NULL
       AND NOT EXISTS (SELECT 1 FROM honor_item hi WHERE hi.pertemuan_tutor_id = pt.id)) AS honor_belum_diproses,
    (SELECT COUNT(*) FROM tagihan t WHERE t.status = 'draft') AS tagihan_draft,
    (SELECT COUNT(*) FROM honor h WHERE h.status = 'draft') AS honor_draft;

-- name: DashboardKeuangan :one
SELECT
    COALESCE((SELECT SUM(pb.jumlah)
     FROM pembayaran_tagihan pb
     WHERE pb.tanggal_bayar >= @awal_bulan::date AND pb.tanggal_bayar < @awal_bulan_depan::date), 0)::numeric AS uang_masuk,
    COALESCE((SELECT SUM(pb.jumlah)
     FROM pembayaran_honor pb
     JOIN honor h ON h.id = pb.honor_id
     WHERE h.role_tutor <> 'owner'
       AND pb.tanggal_bayar >= @awal_bulan::date AND pb.tanggal_bayar < @awal_bulan_depan::date), 0)::numeric AS uang_keluar,
    COALESCE((SELECT SUM(p.bagi_hasil_owner)
     FROM pertemuan p
     WHERE p.status = 'selesai'
       AND p.tanggal >= @awal_bulan::date AND p.tanggal < @awal_bulan_depan::date), 0)::numeric AS bagi_hasil_owner,
    COALESCE((SELECT SUM(pt.honor + pt.honor_tambahan)
     FROM pertemuan_tutor pt
     JOIN pertemuan p ON p.id = pt.pertemuan_id
     JOIN users u ON u.id = pt.tutor_id
     WHERE u.role = 'owner'
       AND p.status = 'selesai'
       AND p.bagi_hasil_tutor IS NOT NULL
       AND p.tanggal >= @awal_bulan::date AND p.tanggal < @awal_bulan_depan::date), 0)::numeric AS honor_owner,
    COALESCE((SELECT SUM(v.sisa)
     FROM v_tagihan_status v
     JOIN tagihan t ON t.id = v.tagihan_id
     WHERE t.status = 'final'), 0)::numeric AS sisa_tagihan,
    COALESCE((SELECT SUM(v.sisa)
     FROM v_honor_status v
     JOIN honor h ON h.id = v.honor_id
     WHERE h.status = 'final' AND h.role_tutor <> 'owner'), 0)::numeric AS sisa_honor;

-- name: DashboardGrafik :many
SELECT date_trunc('month', k.tanggal_bayar)::date AS bulan,
       COALESCE(SUM(k.masuk), 0)::numeric AS uang_masuk,
       COALESCE(SUM(k.keluar), 0)::numeric AS uang_keluar
FROM (
    SELECT pt.tanggal_bayar, pt.jumlah AS masuk, 0::numeric AS keluar
    FROM pembayaran_tagihan pt
    WHERE pt.tanggal_bayar >= @dari::date AND pt.tanggal_bayar < @sebelum::date
    UNION ALL
    SELECT ph.tanggal_bayar, 0::numeric AS masuk, ph.jumlah AS keluar
    FROM pembayaran_honor ph
    JOIN honor h ON h.id = ph.honor_id
    WHERE h.role_tutor <> 'owner'
      AND ph.tanggal_bayar >= @dari::date AND ph.tanggal_bayar < @sebelum::date
) k
GROUP BY 1
ORDER BY 1;

-- name: DashboardTindakLanjutTutor :one
WITH aktif AS (
    SELECT p.id, p.absensi_at, p.tanggal + p.jam_mulai <= @sekarang::timestamp AS sudah_mulai
    FROM pertemuan p
    JOIN pertemuan_tutor pt ON pt.pertemuan_id = p.id AND pt.tutor_id = @tutor_id::uuid
    WHERE p.status = 'terjadwal'
), belum_dinilai AS (
    SELECT ps.pertemuan_id, pt.tutor_id
    FROM aktif a
    JOIN pertemuan_siswa ps ON ps.pertemuan_id = a.id AND ps.is_hadir
    JOIN pertemuan_tutor pt ON pt.pertemuan_id = a.id
    WHERE NOT EXISTS (
        SELECT 1 FROM penilaian pn
        WHERE pn.pertemuan_siswa_id = ps.id AND pn.tutor_id = pt.tutor_id
          AND EXISTS (SELECT 1 FROM komponen_penilaian kp WHERE kp.penilaian_id = pn.id)
          AND NOT EXISTS (SELECT 1 FROM komponen_penilaian kp WHERE kp.penilaian_id = pn.id AND kp.nilai IS NULL)
    )
), progres AS (
    SELECT a.sudah_mulai,
           a.absensi_at IS NOT NULL AS ada_absensi,
           EXISTS (SELECT 1 FROM pertemuan_materi pm WHERE pm.pertemuan_id = a.id) AS ada_materi,
           EXISTS (SELECT 1 FROM dokumentasi_pertemuan d WHERE d.pertemuan_id = a.id) AS ada_dokumentasi,
           EXISTS (SELECT 1 FROM belum_dinilai b WHERE b.pertemuan_id = a.id AND b.tutor_id = @tutor_id::uuid) AS penilaian_saya_kurang,
           EXISTS (SELECT 1 FROM belum_dinilai b WHERE b.pertemuan_id = a.id) AS penilaian_kurang
    FROM aktif a
)
SELECT
    COUNT(*) FILTER (WHERE NOT ada_materi) AS materi_belum_diisi,
    COUNT(*) FILTER (WHERE sudah_mulai AND NOT ada_absensi) AS absensi_belum_diisi,
    COUNT(*) FILTER (WHERE ada_absensi AND penilaian_saya_kurang) AS penilaian_belum_lengkap,
    COUNT(*) FILTER (WHERE sudah_mulai AND NOT ada_dokumentasi) AS dokumentasi_belum_ada,
    COUNT(*) FILTER (WHERE ada_materi AND ada_absensi AND ada_dokumentasi AND NOT penilaian_kurang) AS siap_diselesaikan
FROM progres;

-- name: DashboardHonorTutor :one
SELECT
    COALESCE((SELECT SUM(pb.jumlah)
     FROM pembayaran_honor pb
     JOIN honor h ON h.id = pb.honor_id
     WHERE h.tutor_id = @tutor_id::uuid
       AND pb.tanggal_bayar >= @awal_bulan::date AND pb.tanggal_bayar < @awal_bulan_depan::date), 0)::numeric AS honor_diterima,
    COALESCE((SELECT SUM(v.sisa)
     FROM v_honor_status v
     JOIN honor h ON h.id = v.honor_id
     WHERE h.tutor_id = @tutor_id::uuid AND h.status = 'final'), 0)::numeric AS honor_belum_dibayar;
