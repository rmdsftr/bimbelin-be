-- +goose Up
ALTER TABLE komponen_penilaian ADD COLUMN materi_id BIGINT;

UPDATE komponen_penilaian kp SET materi_id = tm.materi_id
FROM tujuan_materi tm
WHERE tm.id = kp.tujuan_materi_id;

ALTER TABLE komponen_penilaian
    ALTER COLUMN materi_id SET NOT NULL,
    ADD CONSTRAINT komponen_penilaian_materi_id_fkey
        FOREIGN KEY (materi_id) REFERENCES materi(id) ON DELETE RESTRICT,
    DROP COLUMN tujuan_materi_id;

CREATE INDEX komponen_penilaian_materi_id_idx ON komponen_penilaian (materi_id);

DROP TABLE tujuan_materi;

-- +goose Down
CREATE TABLE tujuan_materi (
    id        BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    materi_id BIGINT NOT NULL REFERENCES materi(id) ON DELETE CASCADE,
    urutan    SMALLINT NOT NULL,
    deskripsi VARCHAR(255) NOT NULL,
    UNIQUE (materi_id, urutan)
);

ALTER TABLE komponen_penilaian
    ADD COLUMN tujuan_materi_id BIGINT,
    ADD CONSTRAINT komponen_penilaian_tujuan_materi_id_fkey
        FOREIGN KEY (tujuan_materi_id) REFERENCES tujuan_materi(id) ON DELETE RESTRICT;

CREATE INDEX komponen_penilaian_tujuan_materi_id_idx ON komponen_penilaian (tujuan_materi_id);

ALTER TABLE komponen_penilaian DROP COLUMN materi_id;
