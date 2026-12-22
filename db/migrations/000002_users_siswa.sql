-- +goose Up
CREATE TYPE role_enum AS ENUM ('owner', 'tutor');

CREATE TABLE users (
    id             UUID PRIMARY KEY,               
    nama           VARCHAR(100) NOT NULL,
    email          VARCHAR(150) NOT NULL,
    password       VARCHAR(255),                   
    google_id      VARCHAR(100) UNIQUE,
    role           role_enum NOT NULL,
    foto           VARCHAR(255),
    no_hp          VARCHAR(20),
    nama_bank      VARCHAR(50),
    no_rekening    VARCHAR(30),
    is_active      BOOLEAN NOT NULL DEFAULT TRUE,
    web_session_id VARCHAR(64),
    last_login_at  TIMESTAMPTZ,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT users_login_check CHECK (password IS NOT NULL OR google_id IS NOT NULL)
);

CREATE UNIQUE INDEX users_email_lower_key ON users (LOWER(email));
CREATE TRIGGER users_set_updated_at BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE mapel_tutor (
    user_id  UUID   NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    mapel_id BIGINT NOT NULL REFERENCES mapel(id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, mapel_id)
);
CREATE INDEX mapel_tutor_mapel_id_idx ON mapel_tutor (mapel_id);

CREATE TABLE siswa (
    id         UUID PRIMARY KEY,                   
    nisn       VARCHAR(10) UNIQUE,
    nama_siswa VARCHAR(100) NOT NULL,
    jenjang_id BIGINT NOT NULL REFERENCES jenjang(id) ON DELETE RESTRICT,
    kelas      SMALLINT CHECK (kelas BETWEEN 1 AND 12),
    sekolah    VARCHAR(100),
    nama_wali  VARCHAR(100),
    no_hp_wali VARCHAR(20),
    email_wali VARCHAR(150),
    alamat     TEXT,
    catatan    TEXT,
    is_active  BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX siswa_jenjang_id_idx ON siswa (jenjang_id);
CREATE TRIGGER siswa_set_updated_at BEFORE UPDATE ON siswa
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE tarif_siswa (
    id         UUID PRIMARY KEY,                   
    siswa_id   UUID   NOT NULL REFERENCES siswa(id) ON DELETE CASCADE,
    jenjang_id BIGINT NOT NULL REFERENCES jenjang(id) ON DELETE RESTRICT,
    mapel_id   BIGINT NOT NULL REFERENCES mapel(id) ON DELETE RESTRICT,
    tarif      NUMERIC(18,2) NOT NULL CHECK (tarif >= 0),
    catatan    VARCHAR(255),
    UNIQUE (siswa_id, jenjang_id, mapel_id)
);

-- +goose Down
DROP TABLE tarif_siswa;
DROP TABLE siswa;
DROP TABLE mapel_tutor;
DROP TABLE users;
DROP TYPE role_enum;
