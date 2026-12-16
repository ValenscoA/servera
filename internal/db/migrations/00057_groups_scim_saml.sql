-- Groups, SCIM and SAML (ADR 0073).

-- +goose Up
ALTER TABLE sign_in_providers DROP CONSTRAINT sign_in_providers_kind_check;
ALTER TABLE sign_in_providers ADD CONSTRAINT sign_in_providers_kind_check CHECK (kind IN ('oidc', 'github', 'saml'));
ALTER TABLE sign_in_providers
    -- The claim or attribute that carries a person's groups, and what each group gives:
    -- [{"group": "engineering", "workspaceId": "…", "role": "member"}].
    ADD COLUMN groups_claim text NOT NULL DEFAULT '',
    ADD COLUMN group_mappings jsonb NOT NULL DEFAULT '[]',
    ADD COLUMN require_group boolean NOT NULL DEFAULT false,
    -- SAML: the identity provider's metadata, as fetched or pasted, and where it came from.
    ADD COLUMN saml_metadata text NOT NULL DEFAULT '',
    ADD COLUMN saml_metadata_url text NOT NULL DEFAULT '',
    -- SCIM: the hash of the provider's bearer token.
    ADD COLUMN scim_token_hash bytea;

-- A disabled account cannot sign in by any means, and its tokens do not work.
ALTER TABLE users ADD COLUMN disabled_at timestamptz;

-- A membership a provider's group mapping made; one made by hand or by an invitation has none, and
-- no mapping ever changes it.
ALTER TABLE workspace_members ADD COLUMN managed_by uuid REFERENCES sign_in_providers(id) ON DELETE SET NULL;

-- SCIM groups, as the provider sends them.
CREATE TABLE scim_groups (
    id           uuid PRIMARY KEY,
    provider_id  uuid NOT NULL REFERENCES sign_in_providers(id) ON DELETE CASCADE,
    display_name text NOT NULL,
    external_id  text NOT NULL DEFAULT '',
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now(),
    UNIQUE (provider_id, display_name)
);
CREATE TABLE scim_group_members (
    group_id uuid NOT NULL REFERENCES scim_groups(id) ON DELETE CASCADE,
    user_id  uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    PRIMARY KEY (group_id, user_id)
);
-- SCIM users a provider made or claimed, with the id the provider knows them by.
CREATE TABLE scim_users (
    provider_id uuid NOT NULL REFERENCES sign_in_providers(id) ON DELETE CASCADE,
    user_id     uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    external_id text NOT NULL DEFAULT '',
    PRIMARY KEY (provider_id, user_id)
);

-- +goose Down
DROP TABLE scim_users;
DROP TABLE scim_group_members;
DROP TABLE scim_groups;
ALTER TABLE workspace_members DROP COLUMN managed_by;
ALTER TABLE users DROP COLUMN disabled_at;
ALTER TABLE sign_in_providers DROP COLUMN scim_token_hash, DROP COLUMN saml_metadata_url, DROP COLUMN saml_metadata,
    DROP COLUMN require_group, DROP COLUMN group_mappings, DROP COLUMN groups_claim;
DELETE FROM sign_in_providers WHERE kind = 'saml';
ALTER TABLE sign_in_providers DROP CONSTRAINT sign_in_providers_kind_check;
ALTER TABLE sign_in_providers ADD CONSTRAINT sign_in_providers_kind_check CHECK (kind IN ('oidc', 'github'));
