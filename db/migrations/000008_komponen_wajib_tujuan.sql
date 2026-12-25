-- +goose Up
DELETE FROM komponen_penilaian WHERE tujuan_materi_id IS NULL;

UPDATE komponen_penilaian SET urutan = -urutan;

UPDATE komponen_penilaian kp SET urutan = r.rn
FROM (
    SELECT id, ROW_NUMBER() OVER (PARTITION BY penilaian_id ORDER BY urutan DESC) AS rn
    FROM komponen_penilaian
) AS r
WHERE kp.id = r.id;

ALTER TABLE komponen_penilaian
    DROP CONSTRAINT komponen_penilaian_tujuan_materi_id_fkey,
    ALTER COLUMN tujuan_materi_id SET NOT NULL,
    ADD CONSTRAINT komponen_penilaian_tujuan_materi_id_fkey
        FOREIGN KEY (tujuan_materi_id) REFERENCES tujuan_materi(id) ON DELETE RESTRICT;

CREATE INDEX komponen_penilaian_tujuan_materi_id_idx ON komponen_penilaian (tujuan_materi_id);

-- +goose Down
DROP INDEX komponen_penilaian_tujuan_materi_id_idx;

ALTER TABLE komponen_penilaian
    DROP CONSTRAINT komponen_penilaian_tujuan_materi_id_fkey,
    ALTER COLUMN tujuan_materi_id DROP NOT NULL,
    ADD CONSTRAINT komponen_penilaian_tujuan_materi_id_fkey
        FOREIGN KEY (tujuan_materi_id) REFERENCES tujuan_materi(id) ON DELETE SET NULL;
