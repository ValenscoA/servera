# FreshRSS on Servera

Self-hosted RSS and Atom feed aggregator with API access and extensions, on Postgres.

- Category: Content
- License: AGPL-3.0
- Website: https://freshrss.org
- Template: https://github.com/servera-build/servera/tree/main/templates/freshrss
- Deployed and checked on a test server every night.

## What it creates

- FreshRSS: on its own domain (`freshrss/freshrss:1`)
- Postgres: managed database (`postgres:18`)

Generated for it: ADMIN_PASSWORD, POSTGRES_PASSWORD.

## The first sign-in

admin with ADMIN_PASSWORD (also set as the initial API password).

## Start it

On a Servera installation: New Project → Template → FreshRSS, or `servera add -t freshrss`.
