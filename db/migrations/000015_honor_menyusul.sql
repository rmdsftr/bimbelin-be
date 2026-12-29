-- +goose Up
ALTER TABLE pertemuan_tutor ALTER COLUMN honor DROP NOT NULL;
ALTER TABLE pertemuan_tutor ADD CONSTRAINT pertemuan_tutor_honor_kosong_check CHECK (honor IS NOT NULL OR honor_tambahan = 0);

ALTER TABLE pertemuan
    ALTER COLUMN bagi_hasil_tutor DROP DEFAULT,
    ALTER COLUMN bagi_hasil_tutor DROP NOT NULL;

-- +goose Down
UPDATE pertemuan_tutor SET honor = 0 WHERE honor IS NULL;
UPDATE pertemuan p SET
    bagi_hasil_tutor = COALESCE((SELECT SUM(pt.total_honor) FROM pertemuan_tutor pt WHERE pt.pertemuan_id = p.id), 0)
WHERE p.bagi_hasil_tutor IS NULL;

ALTER TABLE pertemuan
    ALTER COLUMN bagi_hasil_tutor SET DEFAULT 0,
    ALTER COLUMN bagi_hasil_tutor SET NOT NULL;

ALTER TABLE pertemuan_tutor DROP CONSTRAINT pertemuan_tutor_honor_kosong_check;
ALTER TABLE pertemuan_tutor ALTER COLUMN honor SET NOT NULL;
