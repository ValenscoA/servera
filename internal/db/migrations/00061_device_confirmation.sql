-- +goose Up
-- When a paired app last confirmed its account's password (ADR 0079). The most sensitive settings,
-- dashboard-only for every token before, take an app's token for ten minutes after it confirms.
ALTER TABLE api_tokens ADD COLUMN confirmed_at timestamptz;

-- +goose Down
ALTER TABLE api_tokens DROP COLUMN confirmed_at;
