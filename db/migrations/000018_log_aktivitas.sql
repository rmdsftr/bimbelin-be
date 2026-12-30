-- +goose Up
CREATE TABLE log_aktivitas (
    id         UUID PRIMARY KEY,
    user_id    UUID REFERENCES users(id) ON DELETE SET NULL,
    aktivitas  TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX log_aktivitas_created_at_idx ON log_aktivitas (created_at);
CREATE INDEX log_aktivitas_user_id_idx ON log_aktivitas (user_id);

-- +goose Down
DROP TABLE log_aktivitas;
