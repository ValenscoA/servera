# Umami on Servera

Privacy-friendly web analytics, a Google Analytics alternative, on Postgres.

- Category: Analytics
- License: MIT
- Website: https://umami.is
- Template: https://github.com/servera-build/servera/tree/main/templates/umami
- Deployed and checked on a test server every night.

## What it creates

- Umami: on its own domain (`ghcr.io/umami-software/umami:postgresql-latest`)
- Postgres: managed database (`postgres:18`)

Generated for it: APP_SECRET, POSTGRES_PASSWORD.

## The first sign-in

admin with the password umami, which every Umami starts with: sign in and change it right away, as anyone can until you do.

## Start it

On a Servera installation: New Project → Template → Umami, or `servera add -t umami`.
