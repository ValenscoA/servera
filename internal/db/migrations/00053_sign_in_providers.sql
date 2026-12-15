-- Sign-in through an identity provider (ADR 0065): OpenID Connect providers and GitHub, the
-- identities that link people to their accounts, and sessions they start, which last a day.

-- +goose Up
CREATE TABLE sign_in_providers (
    id                uuid PRIMARY KEY,
    kind              text        NOT NULL CHECK (kind IN ('oidc', 'github')),
    name              text        NOT NULL,
    issuer            text        NOT NULL DEFAULT '',
    client_id         text        NOT NULL DEFAULT '',
    client_secret     bytea,                       -- sealed
    allowed_domains   text[]      NOT NULL DEFAULT '{}',
    -- trust_email takes the provider's address as checked when it does not say so (Microsoft Entra).
    trust_email       boolean     NOT NULL DEFAULT false,
    join_workspace_id uuid        REFERENCES workspaces (id) ON DELETE SET NULL,
    join_role         text        NOT NULL DEFAULT 'member' CHECK (join_role IN ('viewer', 'member', 'admin')),
    created_at        timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE user_identities (
    provider_id uuid        NOT NULL REFERENCES sign_in_providers (id) ON DELETE CASCADE,
    subject     text        NOT NULL,
    user_id     uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    email       text        NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (provider_id, subject)
);
CREATE INDEX user_identities_user ON user_identities (user_id);

ALTER TABLE sessions ADD COLUMN sso boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE sessions DROP COLUMN sso;
DROP TABLE user_identities;
DROP TABLE sign_in_providers;
