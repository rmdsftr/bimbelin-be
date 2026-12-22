-- +goose Up
-- +goose StatementBegin
CREATE FUNCTION set_updated_at() RETURNS trigger AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TABLE jenjang (
    id                   BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    nama_jenjang         VARCHAR(20) NOT NULL UNIQUE,
    urutan               SMALLINT,
    default_tarif        NUMERIC(18,2) CHECK (default_tarif >= 0),
    default_durasi_menit SMALLINT CHECK (default_durasi_menit > 0)
);

CREATE TABLE mapel (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    nama_mapel VARCHAR(100) NOT NULL UNIQUE,
    is_active  BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE materi (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    mapel_id   BIGINT NOT NULL REFERENCES mapel(id) ON DELETE RESTRICT,
    jenjang_id BIGINT NOT NULL REFERENCES jenjang(id) ON DELETE RESTRICT,
    topik      VARCHAR(150) NOT NULL,
    deskripsi  TEXT,
    urutan     SMALLINT,
    is_active  BOOLEAN NOT NULL DEFAULT TRUE,
    UNIQUE (mapel_id, jenjang_id, topik)
);
CREATE INDEX materi_jenjang_id_idx ON materi (jenjang_id);

CREATE TABLE tujuan_materi (
    id        BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    materi_id BIGINT NOT NULL REFERENCES materi(id) ON DELETE CASCADE,
    urutan    SMALLINT NOT NULL,
    deskripsi VARCHAR(255) NOT NULL,
    UNIQUE (materi_id, urutan)
);

-- +goose Down
DROP TABLE tujuan_materi;
DROP TABLE materi;
DROP TABLE mapel;
DROP TABLE jenjang;
DROP FUNCTION set_updated_at();
