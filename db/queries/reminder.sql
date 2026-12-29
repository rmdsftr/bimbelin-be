-- name: ListJadwalReminder :many
SELECT u.id AS tutor_id, u.nickname, u.email, u.role,
       m.nama_mapel, p.lokasi, p.jam_mulai, p.durasi_menit,
       (SELECT COUNT(*) FROM pertemuan_siswa ps WHERE ps.pertemuan_id = p.id) AS jumlah_siswa
FROM pertemuan p
JOIN pertemuan_tutor pt ON pt.pertemuan_id = p.id
JOIN users u ON u.id = pt.tutor_id
JOIN mapel m ON m.id = p.mapel_id
WHERE p.tanggal = @tanggal::date AND p.status = 'terjadwal' AND u.is_active
ORDER BY u.id, p.jam_mulai, p.id;
