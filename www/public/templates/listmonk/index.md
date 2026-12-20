# listmonk on Servera

Newsletters and mailing lists, with subscribers, campaigns and templates, on Postgres.

- Category: Marketing
- License: AGPL-3.0
- Website: https://listmonk.app
- Template: https://github.com/servera-build/servera/tree/main/templates/listmonk
- Deployed and checked on a test server every night.

## What it creates

- listmonk: on its own domain (`listmonk/listmonk:v6.2.0`)
- Postgres: managed database (`postgres:18`)

Generated for it: LISTMONK_ADMIN_PASSWORD, POSTGRES_PASSWORD.

## The first sign-in

admin with LISTMONK_ADMIN_PASSWORD; then set Settings → General → Root URL to its domain, which email links use.

## Start it

On a Servera installation: New Project → Template → listmonk, or `servera add -t listmonk`.
