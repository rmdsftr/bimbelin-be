-- +goose Up
ALTER TABLE pertemuan_siswa DROP CONSTRAINT pertemuan_siswa_biaya_tambahan_check;
ALTER TABLE pertemuan_siswa ADD CONSTRAINT pertemuan_siswa_tarif_biaya_check CHECK (tarif + biaya_tambahan >= 0);

-- +goose Down
ALTER TABLE pertemuan_siswa DROP CONSTRAINT pertemuan_siswa_tarif_biaya_check;
ALTER TABLE pertemuan_siswa ADD CONSTRAINT pertemuan_siswa_biaya_tambahan_check CHECK (biaya_tambahan >= 0);
