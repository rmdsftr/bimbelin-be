-- +goose Up
CREATE TYPE status_dokumen_enum AS ENUM ('draft', 'final');

CREATE TABLE penilaian (
    id                 UUID PRIMARY KEY,           
    pertemuan_siswa_id UUID NOT NULL REFERENCES pertemuan_siswa(id) ON DELETE CASCADE,
    tutor_id           UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    catatan_tutor      TEXT,
    status             status_dokumen_enum NOT NULL DEFAULT 'draft',
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (pertemuan_siswa_id, tutor_id)
);
CREATE INDEX penilaian_tutor_id_idx ON penilaian (tutor_id);
CREATE TRIGGER penilaian_set_updated_at BEFORE UPDATE ON penilaian
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE komponen_penilaian (
    id               UUID PRIMARY KEY,             
    penilaian_id     UUID NOT NULL REFERENCES penilaian(id) ON DELETE CASCADE,
    urutan           SMALLINT NOT NULL,
    tujuan_materi_id BIGINT REFERENCES tujuan_materi(id) ON DELETE SET NULL,
    komponen         VARCHAR(255) NOT NULL,
    capaian_siswa    VARCHAR(255),
    nilai            SMALLINT CHECK (nilai BETWEEN 0 AND 100),
    UNIQUE (penilaian_id, urutan)
);

CREATE TABLE laporan_siswa (
    id                UUID PRIMARY KEY,            
    siswa_id          UUID   NOT NULL REFERENCES siswa(id) ON DELETE CASCADE,
    mapel_id          BIGINT NOT NULL REFERENCES mapel(id) ON DELETE RESTRICT,
    periode_mulai     DATE NOT NULL,
    periode_selesai   DATE NOT NULL,
    narasi            TEXT NOT NULL,
    status            status_dokumen_enum NOT NULL DEFAULT 'draft',
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_generated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by        UUID REFERENCES users(id) ON DELETE RESTRICT,
    CONSTRAINT laporan_siswa_periode_check CHECK (periode_selesai >= periode_mulai)
);
CREATE INDEX laporan_siswa_siswa_id_idx ON laporan_siswa (siswa_id);

-- +goose Down
DROP TABLE laporan_siswa;
DROP TABLE komponen_penilaian;
DROP TABLE penilaian;
DROP TYPE status_dokumen_enum;