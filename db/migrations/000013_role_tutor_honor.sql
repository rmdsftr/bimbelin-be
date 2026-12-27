-- +goose Up
ALTER TABLE honor ADD COLUMN role_tutor role_enum;

ALTER TABLE honor DISABLE TRIGGER honor_set_updated_at;
UPDATE honor h SET role_tutor = u.role FROM users u WHERE u.id = h.tutor_id;
ALTER TABLE honor ENABLE TRIGGER honor_set_updated_at;

ALTER TABLE honor ALTER COLUMN role_tutor SET NOT NULL;

-- +goose Down
ALTER TABLE honor DROP COLUMN role_tutor;
