-- +goose Up
-- A person's picture (ADR 0084): a square PNG or JPEG, shown wherever the person is, in place of
-- their initials.
ALTER TABLE users ADD COLUMN avatar bytea, ADD COLUMN avatar_type text, ADD COLUMN avatar_updated_at timestamptz;

-- +goose Down
ALTER TABLE users DROP COLUMN avatar, DROP COLUMN avatar_type, DROP COLUMN avatar_updated_at;
