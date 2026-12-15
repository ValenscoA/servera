-- Change sets (ADR 0056): changes reviewed and deployed together, with a note, who deployed them
-- and what they changed; each deployment they started points back at its set.

-- +goose Up
CREATE TABLE change_sets (
    id             uuid PRIMARY KEY,
    project_id     uuid        NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    environment_id uuid        NOT NULL REFERENCES environments (id) ON DELETE CASCADE,
    author_id      uuid        REFERENCES users (id) ON DELETE SET NULL,
    message        text        NOT NULL DEFAULT '',
    summary        jsonb       NOT NULL DEFAULT '[]', -- per service: settings changed (paths, values) and variables (names only)
    created_at     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX change_sets_environment_idx ON change_sets (environment_id, created_at DESC);

ALTER TABLE deployments ADD COLUMN change_set_id uuid REFERENCES change_sets (id) ON DELETE SET NULL;
ALTER TABLE deployments ADD COLUMN change_message text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE deployments DROP COLUMN change_message;
ALTER TABLE deployments DROP COLUMN change_set_id;
DROP TABLE change_sets;
