-- +goose Up
-- Phones paired from the dashboard (ADR 0075). A device token is an API token of its own kind:
-- listed with the account's devices rather than its API tokens, and revoked with the rest when a
-- password or two-step sign-in is reset or the account is deactivated.
ALTER TABLE api_tokens
    ADD COLUMN kind         text NOT NULL DEFAULT 'api' CHECK (kind IN ('api', 'device')),
    ADD COLUMN device_model text;

-- A pairing code shown as a QR code: kept only as its hash, works once, for two minutes. It
-- carries the ceiling the dashboard session puts on tokens (ADR 0072: 30 days for a session
-- through an identity provider).
CREATE TABLE device_pairings (
    code_hash     bytea PRIMARY KEY,
    user_id       uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at    timestamptz NOT NULL DEFAULT now(),
    expires_at    timestamptz NOT NULL,
    token_expires timestamptz,
    used_at       timestamptz
);

-- +goose Down
DROP TABLE device_pairings;
ALTER TABLE api_tokens DROP COLUMN device_model, DROP COLUMN kind;
