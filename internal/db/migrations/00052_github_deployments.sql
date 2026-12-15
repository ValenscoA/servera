-- GitHub deployments and check runs (ADR 0064): the ids a deployment's later states update, and a
-- project's choice to show a failed build's log on GitHub.

-- +goose Up
ALTER TABLE deployments ADD COLUMN github_deployment_id bigint, ADD COLUMN github_check_run_id bigint;
ALTER TABLE projects ADD COLUMN github_build_logs boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE projects DROP COLUMN github_build_logs;
ALTER TABLE deployments DROP COLUMN github_check_run_id, DROP COLUMN github_deployment_id;
