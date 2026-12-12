-- How much space a Postgres database's WAL archive takes, as its agent last measured it (ADR 0047).

-- +goose Up
ALTER TABLE wal_shipping ADD COLUMN archive_bytes bigint;

-- +goose Down
ALTER TABLE wal_shipping DROP COLUMN archive_bytes;
