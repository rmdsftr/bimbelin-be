-- +goose Up
ALTER TABLE users ADD COLUMN nickname VARCHAR(100) NOT NULL;
ALTER TABLE siswa ADD COLUMN nickname VARCHAR(100) NOT NULL;

-- +goose Down
ALTER TABLE siswa DROP COLUMN nickname;
ALTER TABLE users DROP COLUMN nickname;
