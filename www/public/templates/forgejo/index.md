# Forgejo on Servera

Community-run Git hosting with pull requests, issues, packages and CI, on Postgres.

- Category: Developer tools
- License: GPL-3.0-or-later
- Website: https://forgejo.org
- Template: https://github.com/servera-build/servera/tree/main/templates/forgejo
- Deployed and checked on a test server every night.

## What it creates

- Forgejo: on its own domain (`codeberg.org/forgejo/forgejo:17`)
- Postgres: managed database (`postgres:18`)

Generated for it: FORGEJO_INTERNAL_TOKEN, FORGEJO_SECRET_KEY, POSTGRES_PASSWORD.

## The first sign-in

The first account to register is the admin. Close sign-up afterwards with FORGEJO__service__DISABLE_REGISTRATION=true.

## Start it

On a Servera installation: New Project → Template → Forgejo, or `servera add -t forgejo`.
