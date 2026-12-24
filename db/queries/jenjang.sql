-- name: CreateJenjang :exec
INSERT INTO jenjang (nama_jenjang, urutan, default_tarif, default_durasi_menit, kelas_min, kelas_max)
VALUES (
    @nama_jenjang,
    (SELECT COALESCE(MAX(urutan), 0) + 1 FROM jenjang),
    sqlc.narg('default_tarif'),
    sqlc.narg('default_durasi_menit'),
    sqlc.narg('kelas_min'),
    sqlc.narg('kelas_max')
);

-- name: ListJenjang :many
SELECT id, nama_jenjang, urutan, default_tarif, default_durasi_menit, kelas_min, kelas_max FROM jenjang ORDER BY urutan, id
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: CountJenjang :one
SELECT COUNT(*) FROM jenjang;

-- name: UpdateUrutanJenjang :execrows
UPDATE jenjang j
SET urutan = u.ord::smallint
FROM unnest(@ids::bigint[]) WITH ORDINALITY AS u(id, ord)
WHERE j.id = u.id;

-- name: UpdateJenjang :execrows
UPDATE jenjang SET
    nama_jenjang = CASE WHEN @set_nama::boolean THEN @nama_jenjang::varchar ELSE nama_jenjang END,
    default_tarif = CASE WHEN @set_tarif::boolean THEN sqlc.narg('default_tarif')::numeric ELSE default_tarif END,
    default_durasi_menit = CASE WHEN @set_durasi::boolean THEN sqlc.narg('default_durasi_menit')::smallint ELSE default_durasi_menit END,
    kelas_min = CASE WHEN @set_kelas::boolean THEN sqlc.narg('kelas_min')::smallint ELSE kelas_min END,
    kelas_max = CASE WHEN @set_kelas::boolean THEN sqlc.narg('kelas_max')::smallint ELSE kelas_max END
WHERE id = @id;

-- name: DeleteJenjang :execrows
DELETE FROM jenjang WHERE id = $1;

-- name: RapikanUrutanJenjang :exec
UPDATE jenjang j
SET urutan = r.rn::smallint
FROM (SELECT id, ROW_NUMBER() OVER (ORDER BY urutan, id) AS rn FROM jenjang) r
WHERE j.id = r.id AND j.urutan <> r.rn;

-- name: SiswaDiLuarRentang :one
SELECT EXISTS (
    SELECT 1 FROM siswa
    WHERE jenjang_id = @id::bigint
      AND kelas NOT BETWEEN @kelas_min::smallint AND @kelas_max::smallint
);
