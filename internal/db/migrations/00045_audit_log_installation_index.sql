-- The audit log's reader (ADR 0054) pages through a workspace's entries with the index it has, and
-- through the installation's own (no workspace) with this one.

-- +goose Up
CREATE INDEX audit_log_installation_idx ON audit_log (created_at DESC, id DESC) WHERE workspace_id IS NULL;

-- +goose Down
DROP INDEX audit_log_installation_idx;
