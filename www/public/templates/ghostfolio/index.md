# Ghostfolio on Servera

Track stocks, ETFs and crypto across your accounts in one private wealth dashboard.

- Category: Finance
- License: AGPL-3.0
- Website: https://ghostfol.io
- Template: https://github.com/servera-build/servera/tree/main/templates/ghostfolio
- Deployed and checked on a test server every night.

## What it creates

- Ghostfolio: on its own domain (`ghostfolio/ghostfolio:3`)
- Postgres: managed database (`postgres:18`)
- Redis: managed database (`valkey/valkey:9`)

Generated for it: ACCESS_TOKEN_SALT, JWT_SECRET_KEY, POSTGRES_PASSWORD, REDIS_PASSWORD.

## The first sign-in

Right after deploying: 1. sign up with Get Started; that first account is the admin and signs in with the security token it is shown, so keep it. 2. Turn off User Signup in Admin Control → Overview; until then anyone can sign up.

## Start it

On a Servera installation: New Project → Template → Ghostfolio, or `servera add -t ghostfolio`.
