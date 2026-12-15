-- Services that sleep while nobody asks for them (ADR 0066): when one fell asleep and when it last
-- woke.

-- +goose Up
ALTER TABLE service_instances ADD COLUMN asleep_at timestamptz, ADD COLUMN woke_at timestamptz;

-- +goose Down
ALTER TABLE service_instances DROP COLUMN asleep_at, DROP COLUMN woke_at;
