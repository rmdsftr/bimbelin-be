-- +goose Up
ALTER TABLE pertemuan_tutor DROP COLUMN persen_honor;
ALTER TABLE pertemuan_tutor ADD CONSTRAINT pertemuan_tutor_total_honor_check CHECK (honor + honor_tambahan >= 0);

ALTER TABLE pertemuan
    ADD COLUMN total_pertemuan  NUMERIC(18,2) NOT NULL DEFAULT 0 CHECK (total_pertemuan >= 0),
    ADD COLUMN bagi_hasil_tutor NUMERIC(18,2) NOT NULL DEFAULT 0 CHECK (bagi_hasil_tutor >= 0),
    ADD COLUMN bagi_hasil_owner NUMERIC(18,2) GENERATED ALWAYS AS (total_pertemuan - bagi_hasil_tutor) STORED;

UPDATE pertemuan p SET
    total_pertemuan  = COALESCE((SELECT SUM(ps.tarif + ps.biaya_tambahan) FROM pertemuan_siswa ps WHERE ps.pertemuan_id = p.id AND ps.is_hadir), 0),
    bagi_hasil_tutor = COALESCE((SELECT SUM(pt.total_honor) FROM pertemuan_tutor pt WHERE pt.pertemuan_id = p.id), 0);

-- +goose Down
ALTER TABLE pertemuan DROP COLUMN bagi_hasil_owner, DROP COLUMN bagi_hasil_tutor, DROP COLUMN total_pertemuan;
ALTER TABLE pertemuan_tutor DROP CONSTRAINT pertemuan_tutor_total_honor_check;
ALTER TABLE pertemuan_tutor ADD COLUMN persen_honor NUMERIC(5,2) NOT NULL DEFAULT 0 CHECK (persen_honor BETWEEN 0 AND 100);
