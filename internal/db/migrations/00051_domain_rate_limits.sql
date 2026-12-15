-- Rate limits at the edge (ADR 0063): requests per client address per window, for one domain.

-- +goose Up
ALTER TABLE domains ADD COLUMN rate_limit jsonb;

-- +goose Down
ALTER TABLE domains DROP COLUMN rate_limit;
