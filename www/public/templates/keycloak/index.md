# Keycloak on Servera

Single sign-on and identity management with OpenID Connect and SAML, on Postgres.

- Category: Security
- License: Apache-2.0
- Website: https://www.keycloak.org
- Template: https://github.com/servera-build/servera/tree/main/templates/keycloak
- Deployed and checked on a test server every night.

## What it creates

- Keycloak: on its own domain (`quay.io/keycloak/keycloak:26.8`)
- Postgres: managed database (`postgres:18`)

Generated for it: KC_BOOTSTRAP_ADMIN_PASSWORD, POSTGRES_PASSWORD.

## The first sign-in

admin with KC_BOOTSTRAP_ADMIN_PASSWORD at /admin. It is a temporary account: create a permanent admin, then delete it.

## Start it

On a Servera installation: New Project → Template → Keycloak, or `servera add -t keycloak`.
