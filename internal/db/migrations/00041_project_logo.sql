-- An optional square logo for a project (PNG or JPEG, at most 256 KiB), as workspaces have; its
-- time versions its address.

-- +goose Up
ALTER TABLE projects ADD COLUMN logo bytea, ADD COLUMN logo_type text, ADD COLUMN logo_updated_at timestamptz;

-- +goose Down
ALTER TABLE projects DROP COLUMN logo, DROP COLUMN logo_type, DROP COLUMN logo_updated_at;
