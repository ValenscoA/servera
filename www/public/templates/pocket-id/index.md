# Pocket ID on Servera

Lightweight, passkey-only OpenID Connect provider for single sign-on, on Postgres.

- Category: Security
- License: BSD-2-Clause
- Website: https://pocket-id.org
- Template: https://github.com/servera-build/servera/tree/main/templates/pocket-id
- Deployed and checked on a test server every night.

## What it creates

- Pocket ID: on its own domain (`ghcr.io/pocket-id/pocket-id:v3`)
- Postgres: managed database (`postgres:18`)

Generated for it: ENCRYPTION_KEY, POSTGRES_PASSWORD.

## The first sign-in

The first person to open the domain creates the admin passkey on the setup page, which closes once claimed: finish it right after deploying. If the only admin is locked out, run servera ssh -s "Pocket ID" -- /app/pocket-id one-time-access-token &lt;user&gt; for a one-time sign-in link.

## Start it

On a Servera installation: New Project → Template → Pocket ID, or `servera add -t pocket-id`.
