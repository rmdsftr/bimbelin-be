-- +goose Up
ALTER TABLE pembayaran_honor ADD COLUMN bukti_path VARCHAR(255);

-- +goose Down
ALTER TABLE pembayaran_honor DROP COLUMN bukti_path;
