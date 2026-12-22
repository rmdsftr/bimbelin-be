-- +goose Up
CREATE TABLE nomor_urut (
    jenis    VARCHAR(3) NOT NULL,                  
    tanggal  DATE NOT NULL,
    terakhir INT NOT NULL,
    PRIMARY KEY (jenis, tanggal)
);

CREATE TABLE tagihan (
    id         UUID PRIMARY KEY,                   
    nomor      VARCHAR(20) NOT NULL UNIQUE,        
    tanggal    DATE NOT NULL DEFAULT CURRENT_DATE,
    siswa_id   UUID NOT NULL REFERENCES siswa(id) ON DELETE RESTRICT,
    subtotal   NUMERIC(18,2) NOT NULL CHECK (subtotal >= 0),
    diskon     NUMERIC(18,2) NOT NULL DEFAULT 0 CHECK (diskon >= 0),
    total      NUMERIC(18,2) GENERATED ALWAYS AS (subtotal - diskon) STORED,
    status     status_dokumen_enum NOT NULL DEFAULT 'draft',
    catatan    TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id) ON DELETE RESTRICT,
    CONSTRAINT tagihan_diskon_max_check CHECK (diskon <= subtotal)
);
CREATE INDEX tagihan_siswa_id_idx ON tagihan (siswa_id);
CREATE TRIGGER tagihan_set_updated_at BEFORE UPDATE ON tagihan
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE tagihan_item (
    id                 UUID PRIMARY KEY,           
    tagihan_id         UUID NOT NULL REFERENCES tagihan(id) ON DELETE CASCADE,
    pertemuan_siswa_id UUID NOT NULL UNIQUE REFERENCES pertemuan_siswa(id) ON DELETE RESTRICT,
    jumlah             NUMERIC(18,2) NOT NULL CHECK (jumlah >= 0)
);
CREATE INDEX tagihan_item_tagihan_id_idx ON tagihan_item (tagihan_id);

CREATE TABLE pembayaran_tagihan (
    id            UUID PRIMARY KEY,                
    tagihan_id    UUID NOT NULL REFERENCES tagihan(id) ON DELETE RESTRICT,
    tanggal_bayar DATE NOT NULL,
    jumlah        NUMERIC(18,2) NOT NULL CHECK (jumlah > 0),
    catatan       TEXT,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by    UUID REFERENCES users(id) ON DELETE RESTRICT
);
CREATE INDEX pembayaran_tagihan_tagihan_id_idx ON pembayaran_tagihan (tagihan_id);

CREATE TABLE honor (
    id          UUID PRIMARY KEY,                  
    nomor       VARCHAR(20) NOT NULL UNIQUE,       
    tanggal     DATE NOT NULL DEFAULT CURRENT_DATE,
    tutor_id    UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    subtotal    NUMERIC(18,2) NOT NULL CHECK (subtotal >= 0),
    penyesuaian NUMERIC(18,2) NOT NULL DEFAULT 0,  
    total       NUMERIC(18,2) GENERATED ALWAYS AS (subtotal + penyesuaian) STORED,
    status      status_dokumen_enum NOT NULL DEFAULT 'draft',
    catatan     TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by  UUID REFERENCES users(id) ON DELETE RESTRICT,
    CONSTRAINT honor_total_min_check CHECK (subtotal + penyesuaian >= 0)
);
CREATE INDEX honor_tutor_id_idx ON honor (tutor_id);
CREATE TRIGGER honor_set_updated_at BEFORE UPDATE ON honor
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE honor_item (
    id                 UUID PRIMARY KEY,           
    honor_id           UUID NOT NULL REFERENCES honor(id) ON DELETE CASCADE,
    pertemuan_tutor_id UUID NOT NULL UNIQUE REFERENCES pertemuan_tutor(id) ON DELETE RESTRICT,
    jumlah             NUMERIC(18,2) NOT NULL CHECK (jumlah >= 0)
);
CREATE INDEX honor_item_honor_id_idx ON honor_item (honor_id);

CREATE TABLE pembayaran_honor (
    id            UUID PRIMARY KEY,                
    honor_id      UUID NOT NULL REFERENCES honor(id) ON DELETE RESTRICT,
    tanggal_bayar DATE NOT NULL,
    jumlah        NUMERIC(18,2) NOT NULL CHECK (jumlah > 0),
    catatan       TEXT,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by    UUID REFERENCES users(id) ON DELETE RESTRICT
);
CREATE INDEX pembayaran_honor_honor_id_idx ON pembayaran_honor (honor_id);

CREATE VIEW v_tagihan_status AS
SELECT t.id AS tagihan_id,
       t.total,
       COALESCE(SUM(p.jumlah), 0)::NUMERIC(18,2)           AS terbayar,
       (t.total - COALESCE(SUM(p.jumlah), 0))::NUMERIC(18,2) AS sisa,
       CASE
           WHEN COALESCE(SUM(p.jumlah), 0) = 0       THEN 'belum'
           WHEN COALESCE(SUM(p.jumlah), 0) < t.total THEN 'sebagian'
           ELSE 'lunas'
       END AS status_pembayaran
FROM tagihan t
LEFT JOIN pembayaran_tagihan p ON p.tagihan_id = t.id
GROUP BY t.id, t.total;

CREATE VIEW v_honor_status AS
SELECT h.id AS honor_id,
       h.total,
       COALESCE(SUM(p.jumlah), 0)::NUMERIC(18,2)           AS terbayar,
       (h.total - COALESCE(SUM(p.jumlah), 0))::NUMERIC(18,2) AS sisa,
       CASE
           WHEN COALESCE(SUM(p.jumlah), 0) = 0       THEN 'belum'
           WHEN COALESCE(SUM(p.jumlah), 0) < h.total THEN 'sebagian'
           ELSE 'lunas'
       END AS status_pembayaran
FROM honor h
LEFT JOIN pembayaran_honor p ON p.honor_id = h.id
GROUP BY h.id, h.total;

-- +goose Down
DROP VIEW v_honor_status;
DROP VIEW v_tagihan_status;
DROP TABLE pembayaran_honor;
DROP TABLE honor_item;
DROP TABLE honor;
DROP TABLE pembayaran_tagihan;
DROP TABLE tagihan_item;
DROP TABLE tagihan;
DROP TABLE nomor_urut;