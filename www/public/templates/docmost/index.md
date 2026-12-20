# Docmost on Servera

Collaborative wiki and documentation, with spaces, pages and permissions, on Postgres and Redis.

- Category: Productivity
- License: AGPL-3.0
- Website: https://docmost.com
- Template: https://github.com/servera-build/servera/tree/main/templates/docmost
- Deployed and checked on a test server every night.

## What it creates

- Docmost: on its own domain (`docmost/docmost:0.98.1`)
- Postgres: managed database (`postgres:18`)
- Redis: managed database (`valkey/valkey:9`)

Generated for it: APP_SECRET, POSTGRES_PASSWORD.

## The first sign-in

The first visit creates the workspace and its owner: open its domain right after deploying and make your account; anyone who gets there first becomes the owner.

## Start it

On a Servera installation: New Project → Template → Docmost, or `servera add -t docmost`.
