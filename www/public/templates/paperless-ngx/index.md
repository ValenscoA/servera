# Paperless-ngx on Servera

Scan, OCR, tag and search your paper documents, on Postgres and Redis.

- Category: Productivity
- License: GPL-3.0
- Website: https://docs.paperless-ngx.com
- Template: https://github.com/servera-build/servera/tree/main/templates/paperless-ngx
- Deployed and checked on a test server every night.

## What it creates

- Paperless-ngx: on its own domain (`ghcr.io/paperless-ngx/paperless-ngx:3.6`)
- Postgres: managed database (`postgres:18`)
- Redis: managed database (`valkey/valkey:9`)

Generated for it: PAPERLESS_ADMIN_PASSWORD, PAPERLESS_SECRET_KEY, POSTGRES_PASSWORD.

## The first sign-in

admin with PAPERLESS_ADMIN_PASSWORD. Upload documents in the browser or by mail.

## Start it

On a Servera installation: New Project → Template → Paperless-ngx, or `servera add -t paperless-ngx`.
