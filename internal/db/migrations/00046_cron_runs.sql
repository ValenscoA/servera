-- Cron runs (ADR 0055): each run of a cron service, how it started and ended, and the end of its
-- output, so the service shows its history and not only lines in its deployment's log.

-- +goose Up
CREATE TABLE cron_runs (
    id             uuid PRIMARY KEY,
    service_id     uuid        NOT NULL REFERENCES services (id) ON DELETE CASCADE,
    environment_id uuid        NOT NULL REFERENCES environments (id) ON DELETE CASCADE,
    deployment_id  uuid        REFERENCES deployments (id) ON DELETE SET NULL,
    trigger        text        NOT NULL CHECK (trigger IN ('schedule', 'manual')),
    triggered_by   uuid        REFERENCES users (id) ON DELETE SET NULL,
    status         text        NOT NULL CHECK (status IN ('running', 'succeeded', 'failed', 'skipped')),
    exit_code      integer,
    detail         text        NOT NULL DEFAULT '',
    output         text        NOT NULL DEFAULT '', -- the last 64 KiB
    started_at     timestamptz NOT NULL DEFAULT now(),
    finished_at    timestamptz
);
CREATE INDEX cron_runs_service_idx ON cron_runs (service_id, environment_id, started_at DESC);

-- +goose Down
DROP TABLE cron_runs;
