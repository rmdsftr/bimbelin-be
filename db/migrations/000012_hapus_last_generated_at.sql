-- +goose Up
ALTER TABLE laporan_siswa DROP COLUMN last_generated_at;

-- +goose Down
ALTER TABLE laporan_siswa ADD COLUMN last_generated_at TIMESTAMPTZ NOT NULL DEFAULT now();

UPDATE laporan_siswa SET last_generated_at = created_at;
