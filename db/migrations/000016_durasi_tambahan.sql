-- +goose Up
ALTER TABLE pertemuan_siswa ADD COLUMN durasi_tambahan SMALLINT NOT NULL DEFAULT 0;
ALTER TABLE pertemuan_siswa ADD CONSTRAINT pertemuan_siswa_durasi_tambahan_check CHECK (durasi_tambahan >= 0 AND (is_hadir OR durasi_tambahan = 0));

-- +goose Down
ALTER TABLE pertemuan_siswa DROP CONSTRAINT pertemuan_siswa_durasi_tambahan_check;
ALTER TABLE pertemuan_siswa DROP COLUMN durasi_tambahan;
