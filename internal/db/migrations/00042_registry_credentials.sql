-- Credentials for private container registries, one set per registry or namespace in a workspace
-- (ADR 0050). A service's image is pulled with the set whose registry is the longest prefix of the
-- image's name; the token is sealed and never read back.

-- +goose Up
CREATE TABLE registry_credentials (
    id           uuid PRIMARY KEY,
    workspace_id uuid        NOT NULL REFERENCES workspaces (id) ON DELETE CASCADE,
    registry     text        NOT NULL, -- host, or host/namespace: ghcr.io, ghcr.io/acme, docker.io/acme
    username     text        NOT NULL,
    secret_enc   bytea       NOT NULL, -- sealed password or access token
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now(),
    UNIQUE (workspace_id, registry)
);

-- +goose Down
DROP TABLE registry_credentials;
