-- name: CreateJenjang :exec
INSERT INTO jenjang (nama_jenjang, urutan, default_tarif, default_durasi_menit)
VALUES ($1, (SELECT COALESCE(MAX(urutan), 0) + 1 FROM jenjang), $2, $3);

-- name: ListJenjang :many
SELECT id, nama_jenjang, urutan, default_tarif, default_durasi_menit FROM jenjang ORDER BY urutan, id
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
    default_durasi_menit = CASE WHEN @set_durasi::boolean THEN sqlc.narg('default_durasi_menit')::smallint ELSE default_durasi_menit END
WHERE id = @id;

-- name: DeleteJenjang :execrows
DELETE FROM jenjang WHERE id = $1;

-- name: RapikanUrutanJenjang :exec
UPDATE jenjang j
SET urutan = r.rn::smallint
FROM (SELECT id, ROW_NUMBER() OVER (ORDER BY urutan, id) AS rn FROM jenjang) r
WHERE j.id = r.id AND j.urutan <> r.rn;
