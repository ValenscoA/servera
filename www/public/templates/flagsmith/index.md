# Flagsmith on Servera

Feature flags and remote config for web, mobile and server apps, on Postgres.

- Category: Developer tools
- License: BSD-3-Clause
- Website: https://www.flagsmith.com
- Template: https://github.com/servera-build/servera/tree/main/templates/flagsmith
- Deployed and checked on a test server every night.

## What it creates

- Flagsmith: on its own domain (`flagsmith/flagsmith:2.299`)
- Postgres: managed database (`postgres:18`)

Generated for it: DJANGO_SECRET_KEY, POSTGRES_PASSWORD.

## The first sign-in

The first person to sign up becomes the organisation's administrator: sign up right after deploying.

## Start it

On a Servera installation: New Project → Template → Flagsmith, or `servera add -t flagsmith`.
