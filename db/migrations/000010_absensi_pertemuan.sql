-- +goose Up
ALTER TABLE pertemuan ADD COLUMN absensi_at TIMESTAMPTZ;

-- +goose Down
ALTER TABLE pertemuan DROP COLUMN absensi_at;
