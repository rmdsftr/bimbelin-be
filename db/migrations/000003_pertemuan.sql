-- +goose Up
CREATE TYPE status_pertemuan_enum AS ENUM ('terjadwal', 'selesai', 'batal');

CREATE TABLE pertemuan (
    id           UUID PRIMARY KEY,                 
    mapel_id     BIGINT NOT NULL REFERENCES mapel(id) ON DELETE RESTRICT,
    tanggal      DATE NOT NULL,
    jam_mulai    TIME NOT NULL,
    durasi_menit SMALLINT NOT NULL CHECK (durasi_menit > 0),
    status       status_pertemuan_enum NOT NULL DEFAULT 'terjadwal',
    lokasi       VARCHAR(255),
    catatan      TEXT,
    created_by   UUID REFERENCES users(id) ON DELETE RESTRICT,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT pertemuan_id_mapel_key UNIQUE (id, mapel_id)
);
CREATE INDEX pertemuan_tanggal_idx ON pertemuan (tanggal);
CREATE INDEX pertemuan_mapel_id_idx ON pertemuan (mapel_id);
CREATE TRIGGER pertemuan_set_updated_at BEFORE UPDATE ON pertemuan
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE pertemuan_materi (
    pertemuan_id UUID     NOT NULL,
    materi_id    BIGINT   NOT NULL,
    mapel_id     BIGINT   NOT NULL,
    urutan       SMALLINT NOT NULL,
    PRIMARY KEY (pertemuan_id, materi_id),
    CONSTRAINT pertemuan_materi_pertemuan_fkey FOREIGN KEY (pertemuan_id, mapel_id)
        REFERENCES pertemuan (id, mapel_id) ON DELETE CASCADE,
    CONSTRAINT pertemuan_materi_materi_fkey FOREIGN KEY (materi_id, mapel_id)
        REFERENCES materi (id, mapel_id) ON DELETE RESTRICT,
    UNIQUE (pertemuan_id, urutan)
);
CREATE INDEX pertemuan_materi_materi_id_idx ON pertemuan_materi (materi_id);

CREATE TABLE dokumentasi_pertemuan (
    id           UUID PRIMARY KEY,                 
    pertemuan_id UUID NOT NULL REFERENCES pertemuan(id) ON DELETE CASCADE,
    file_path    VARCHAR(255) NOT NULL,
    keterangan   VARCHAR(255),
    uploaded_by  UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX dokumentasi_pertemuan_pertemuan_id_idx ON dokumentasi_pertemuan (pertemuan_id);

CREATE TABLE pertemuan_siswa (
    id             UUID PRIMARY KEY,               
    pertemuan_id   UUID NOT NULL REFERENCES pertemuan(id) ON DELETE CASCADE,
    siswa_id       UUID NOT NULL REFERENCES siswa(id) ON DELETE RESTRICT,
    is_hadir       BOOLEAN NOT NULL DEFAULT TRUE,
    tarif          NUMERIC(18,2) NOT NULL CHECK (tarif >= 0),
    biaya_tambahan NUMERIC(18,2) NOT NULL DEFAULT 0 CHECK (biaya_tambahan >= 0),
    catatan        TEXT,
    UNIQUE (pertemuan_id, siswa_id)
);
CREATE INDEX pertemuan_siswa_siswa_id_idx ON pertemuan_siswa (siswa_id);

CREATE TABLE pertemuan_tutor (
    id             UUID PRIMARY KEY,               
    pertemuan_id   UUID NOT NULL REFERENCES pertemuan(id) ON DELETE CASCADE,
    tutor_id       UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    persen_honor   NUMERIC(5,2) NOT NULL CHECK (persen_honor BETWEEN 0 AND 100),
    honor          NUMERIC(18,2) NOT NULL CHECK (honor >= 0),
    honor_tambahan NUMERIC(18,2) NOT NULL DEFAULT 0,
    total_honor    NUMERIC(18,2) GENERATED ALWAYS AS (honor + honor_tambahan) STORED,
    UNIQUE (pertemuan_id, tutor_id)
);
CREATE INDEX pertemuan_tutor_tutor_id_idx ON pertemuan_tutor (tutor_id);

-- +goose Down
DROP TABLE pertemuan_tutor;
DROP TABLE pertemuan_siswa;
DROP TABLE dokumentasi_pertemuan;
DROP TABLE pertemuan_materi;
DROP TABLE pertemuan;
DROP TYPE status_pertemuan_enum;
