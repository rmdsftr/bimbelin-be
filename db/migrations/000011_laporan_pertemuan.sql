-- +goose Up
CREATE TABLE laporan_pertemuan (
    laporan_id         UUID NOT NULL REFERENCES laporan_siswa(id) ON DELETE CASCADE,
    pertemuan_siswa_id UUID NOT NULL REFERENCES pertemuan_siswa(id) ON DELETE RESTRICT,
    PRIMARY KEY (laporan_id, pertemuan_siswa_id),
    CONSTRAINT laporan_pertemuan_pertemuan_siswa_id_key UNIQUE (pertemuan_siswa_id)
);

-- +goose Down
DROP TABLE laporan_pertemuan;
