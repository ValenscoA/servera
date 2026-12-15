-- The files of functions (ADR 0067): one row per distinct set of files, named by the hash of its
-- contents, shared by every config, change set and deployment that points at it.

-- +goose Up
CREATE TABLE code_bundles (
    hash       text PRIMARY KEY,         -- sha256 of the canonical archive, hex
    archive    bytea NOT NULL,           -- the files as a gzipped tar, in path order
    size       integer NOT NULL,         -- the files' total size, uncompressed
    files      integer NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE code_bundles;
