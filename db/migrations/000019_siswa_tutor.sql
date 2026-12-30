-- +goose Up
CREATE TABLE siswa_tutor (
    siswa_id UUID   NOT NULL REFERENCES siswa(id) ON DELETE CASCADE,
    mapel_id BIGINT NOT NULL,
    tutor_id UUID   NOT NULL,
    PRIMARY KEY (siswa_id, mapel_id, tutor_id),
    FOREIGN KEY (tutor_id, mapel_id) REFERENCES mapel_tutor(user_id, mapel_id) ON DELETE CASCADE
);

CREATE INDEX siswa_tutor_tutor_id_mapel_id_idx ON siswa_tutor (tutor_id, mapel_id);

-- +goose Down
DROP TABLE siswa_tutor;
