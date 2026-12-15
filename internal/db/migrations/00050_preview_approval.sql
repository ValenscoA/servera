-- Approving a pull request from a fork (ADR 0059): the one commit a project admin let run.

-- +goose Up
ALTER TABLE previews ADD COLUMN approved_sha text NOT NULL DEFAULT '';
ALTER TABLE previews ADD COLUMN approved_by uuid REFERENCES users (id) ON DELETE SET NULL;
ALTER TABLE previews ADD COLUMN approved_at timestamptz;

-- +goose Down
ALTER TABLE previews DROP COLUMN approved_at;
ALTER TABLE previews DROP COLUMN approved_by;
ALTER TABLE previews DROP COLUMN approved_sha;
