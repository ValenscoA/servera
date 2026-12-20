# Unleash on Servera

Feature flags with gradual rollouts, targeting and A/B tests, on Postgres.

- Category: Developer tools
- License: AGPL-3.0
- Website: https://www.getunleash.io
- Template: https://github.com/servera-build/servera/tree/main/templates/unleash
- Deployed and checked on a test server every night.

## What it creates

- Unleash: on its own domain (`unleashorg/unleash-server:8`)
- Postgres: managed database (`postgres:18`)

Generated for it: ADMIN_PASSWORD, POSTGRES_PASSWORD.

## The first sign-in

admin with ADMIN_PASSWORD.

## Start it

On a Servera installation: New Project → Template → Unleash, or `servera add -t unleash`.
