-- Domains behind sign-in (ADR 0058): a protected domain answers only people who can see its project.

-- +goose Up
ALTER TABLE domains ADD COLUMN protected boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE domains DROP COLUMN protected;
