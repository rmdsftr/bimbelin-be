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
    nama_jenjang         VARCHAR(20) NOT NULL,
    urutan               SMALLINT NOT NULL,
    default_tarif        NUMERIC(18,2) CHECK (default_tarif >= 0),
    default_durasi_menit SMALLINT CHECK (default_durasi_menit > 0),
    kelas_min            SMALLINT CHECK (kelas_min BETWEEN 1 AND 12),
    kelas_max            SMALLINT CHECK (kelas_max BETWEEN 1 AND 12),
    CONSTRAINT jenjang_rentang_kelas_check CHECK (
        (kelas_min IS NULL) = (kelas_max IS NULL) AND (kelas_min IS NULL OR kelas_min <= kelas_max)
    )
);
CREATE UNIQUE INDEX jenjang_nama_jenjang_lower_key ON jenjang (LOWER(nama_jenjang));

CREATE TABLE mapel (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    nama_mapel VARCHAR(100) NOT NULL,
    is_active  BOOLEAN NOT NULL DEFAULT TRUE
);
CREATE UNIQUE INDEX mapel_nama_mapel_lower_key ON mapel (LOWER(nama_mapel));

CREATE TABLE materi (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    mapel_id   BIGINT NOT NULL REFERENCES mapel(id) ON DELETE RESTRICT,
    jenjang_id BIGINT NOT NULL REFERENCES jenjang(id) ON DELETE RESTRICT,
    topik      VARCHAR(150) NOT NULL,
    deskripsi  TEXT,
    urutan     SMALLINT NOT NULL,
    is_active  BOOLEAN NOT NULL DEFAULT TRUE,
    CONSTRAINT materi_id_mapel_key UNIQUE (id, mapel_id)
);
CREATE UNIQUE INDEX materi_mapel_jenjang_topik_lower_key ON materi (mapel_id, jenjang_id, LOWER(topik));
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
