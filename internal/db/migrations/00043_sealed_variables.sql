-- Sealed variables (ADR 0051): a value services get but nobody reads back through the API, and that
-- an environment copy or a pull request preview does not take along. Sealing cannot be undone.

-- +goose Up
ALTER TABLE variables ADD COLUMN sealed boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE variables DROP COLUMN sealed;
