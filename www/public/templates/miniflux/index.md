# Miniflux on Servera

A minimalist feed reader for RSS, Atom and JSON Feed, on Postgres.

- Category: Content
- License: Apache-2.0
- Website: https://miniflux.app
- Template: https://github.com/servera-build/servera/tree/main/templates/miniflux
- Deployed and checked on a test server every night.

## What it creates

- Miniflux: on its own domain (`miniflux/miniflux:2.3.6`)
- Postgres: managed database (`postgres:18`)

Generated for it: ADMIN_PASSWORD, POSTGRES_PASSWORD.

## The first sign-in

admin with ADMIN_PASSWORD.

## Start it

On a Servera installation: New Project → Template → Miniflux, or `servera add -t miniflux`.
