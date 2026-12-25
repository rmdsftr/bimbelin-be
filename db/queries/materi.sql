-- name: CekMapelAktif :one
SELECT is_active FROM mapel WHERE id = $1 FOR SHARE;

-- name: CreateMateri :one
INSERT INTO materi (mapel_id, jenjang_id, topik, deskripsi, urutan)
VALUES (
    @mapel_id::bigint,
    @jenjang_id::bigint,
    @topik,
    sqlc.narg('deskripsi'),
    (SELECT COALESCE(MAX(m.urutan), 0) + 1 FROM materi m WHERE m.mapel_id = @mapel_id::bigint AND m.jenjang_id = @jenjang_id::bigint)
)
RETURNING id;

-- name: CreateTujuanMateri :exec
INSERT INTO tujuan_materi (materi_id, urutan, deskripsi)
SELECT @materi_id::bigint, u.ord::smallint, u.deskripsi
FROM unnest(@deskripsi::text[]) WITH ORDINALITY AS u(deskripsi, ord);

-- name: ListMateri :many
SELECT mt.id, mt.mapel_id, mp.nama_mapel, mt.jenjang_id, j.nama_jenjang,
       mt.topik, mt.deskripsi, mt.urutan, mt.is_active
FROM materi mt
JOIN mapel mp ON mp.id = mt.mapel_id
JOIN jenjang j ON j.id = mt.jenjang_id
WHERE mt.is_active = @is_active::boolean
  AND (sqlc.narg(tutor_id)::uuid IS NULL OR EXISTS (
    SELECT 1 FROM mapel_tutor mtr
    WHERE mtr.mapel_id = mt.mapel_id AND mtr.user_id = sqlc.narg(tutor_id)::uuid
  ))
  AND (sqlc.narg(jenjang)::text IS NULL OR LOWER(j.nama_jenjang) = LOWER(sqlc.narg(jenjang)::text))
  AND (sqlc.narg(mapel)::text IS NULL OR LOWER(mp.nama_mapel) = LOWER(sqlc.narg(mapel)::text))
  AND (
    sqlc.narg(search)::text IS NULL
    OR mt.topik ILIKE '%' || sqlc.narg(search)::text || '%'
    OR mt.deskripsi ILIKE '%' || sqlc.narg(search)::text || '%'
    OR EXISTS (
      SELECT 1 FROM tujuan_materi tm
      WHERE tm.materi_id = mt.id
        AND tm.deskripsi ILIKE '%' || sqlc.narg(search)::text || '%'
    )
  )
ORDER BY LOWER(mp.nama_mapel), j.urutan, mt.urutan, mt.id
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: CountMateri :one
SELECT COUNT(*)
FROM materi mt
JOIN mapel mp ON mp.id = mt.mapel_id
JOIN jenjang j ON j.id = mt.jenjang_id
WHERE mt.is_active = @is_active::boolean
  AND (sqlc.narg(tutor_id)::uuid IS NULL OR EXISTS (
    SELECT 1 FROM mapel_tutor mtr
    WHERE mtr.mapel_id = mt.mapel_id AND mtr.user_id = sqlc.narg(tutor_id)::uuid
  ))
  AND (sqlc.narg(jenjang)::text IS NULL OR LOWER(j.nama_jenjang) = LOWER(sqlc.narg(jenjang)::text))
  AND (sqlc.narg(mapel)::text IS NULL OR LOWER(mp.nama_mapel) = LOWER(sqlc.narg(mapel)::text))
  AND (
    sqlc.narg(search)::text IS NULL
    OR mt.topik ILIKE '%' || sqlc.narg(search)::text || '%'
    OR mt.deskripsi ILIKE '%' || sqlc.narg(search)::text || '%'
    OR EXISTS (
      SELECT 1 FROM tujuan_materi tm
      WHERE tm.materi_id = mt.id
        AND tm.deskripsi ILIKE '%' || sqlc.narg(search)::text || '%'
    )
  );

-- name: ListTujuanByMateri :many
SELECT id, materi_id, urutan, deskripsi FROM tujuan_materi
WHERE materi_id = ANY(@materi_ids::bigint[])
ORDER BY materi_id, urutan;

-- name: NonaktifkanMateriByMapel :exec
UPDATE materi SET is_active = FALSE WHERE mapel_id = $1 AND is_active;

-- name: AktifkanMateriByMapel :exec
UPDATE materi SET is_active = TRUE WHERE mapel_id = $1 AND NOT is_active;

-- name: GetMapelMateri :one
SELECT mp.id AS mapel_id, mp.is_active
FROM materi mt
JOIN mapel mp ON mp.id = mt.mapel_id
WHERE mt.id = $1
FOR SHARE OF mp;

-- name: LockMateri :exec
SELECT id FROM materi WHERE id = $1 FOR UPDATE;

-- name: UpdateMateri :exec
UPDATE materi SET
    topik = CASE WHEN @set_topik::boolean THEN @topik::varchar ELSE topik END,
    deskripsi = CASE WHEN @set_deskripsi::boolean THEN sqlc.narg('deskripsi')::text ELSE deskripsi END
WHERE id = @id::bigint;

-- name: ListTujuanIDByMateri :many
SELECT id FROM tujuan_materi WHERE materi_id = $1;

-- name: DeleteTujuanSelain :exec
DELETE FROM tujuan_materi
WHERE materi_id = @materi_id::bigint AND NOT (id = ANY(@keep_ids::bigint[]));

-- name: NegasiUrutanTujuan :exec
UPDATE tujuan_materi SET urutan = -urutan WHERE materi_id = $1;

-- name: UpdateTujuanMateri :exec
UPDATE tujuan_materi t
SET urutan = u.urutan, deskripsi = u.deskripsi
FROM (
    SELECT unnest(@ids::bigint[]) AS id,
           unnest(@urutan::smallint[]) AS urutan,
           unnest(@deskripsi::text[]) AS deskripsi
) AS u
WHERE t.id = u.id AND t.materi_id = @materi_id::bigint;

-- name: InsertTujuanMateri :exec
INSERT INTO tujuan_materi (materi_id, urutan, deskripsi)
SELECT @materi_id::bigint, u.urutan, u.deskripsi
FROM (
    SELECT unnest(@urutan::smallint[]) AS urutan,
           unnest(@deskripsi::text[]) AS deskripsi
) AS u;

-- name: UpdateUrutanTujuanMateri :execrows
UPDATE tujuan_materi t
SET urutan = u.ord::smallint
FROM unnest(@ids::bigint[]) WITH ORDINALITY AS u(id, ord)
WHERE t.id = u.id AND t.materi_id = @materi_id::bigint;

-- name: GetMateriUntukHapus :one
SELECT mt.mapel_id, mt.jenjang_id
FROM materi mt
JOIN mapel mp ON mp.id = mt.mapel_id
WHERE mt.id = $1
FOR SHARE OF mp;

-- name: DeleteMateri :exec
DELETE FROM materi WHERE id = $1;

-- name: RapikanUrutanMateri :exec
UPDATE materi m
SET urutan = r.rn::smallint
FROM (
    SELECT id, ROW_NUMBER() OVER (ORDER BY urutan, id) AS rn
    FROM materi
    WHERE mapel_id = @mapel_id::bigint AND jenjang_id = @jenjang_id::bigint
) r
WHERE m.id = r.id AND m.urutan <> r.rn;

-- name: ListMateriIDByMapelJenjang :many
SELECT id FROM materi
WHERE mapel_id = @mapel_id::bigint AND jenjang_id = @jenjang_id::bigint
FOR UPDATE;

-- name: UpdateUrutanMateri :execrows
UPDATE materi m
SET urutan = u.ord::smallint
FROM unnest(@ids::bigint[]) WITH ORDINALITY AS u(id, ord)
WHERE m.id = u.id AND m.mapel_id = @mapel_id::bigint AND m.jenjang_id = @jenjang_id::bigint;

-- name: MengampuMapel :one
SELECT EXISTS (SELECT 1 FROM mapel_tutor WHERE user_id = @user_id::uuid AND mapel_id = @mapel_id::bigint);
