# NocoDB on Servera

Spreadsheet views, forms and an API over your tables, an Airtable alternative, on Postgres.

- Category: Developer tools
- License: Sustainable Use License
- Website: https://nocodb.com
- Template: https://github.com/servera-build/servera/tree/main/templates/nocodb
- Deployed and checked on a test server every night.

## What it creates

- NocoDB: on its own domain (`nocodb/nocodb:2026.11.0`)
- Postgres: managed database (`postgres:18`)

Generated for it: NC_ADMIN_PASSWORD, NC_AUTH_JWT_SECRET, POSTGRES_PASSWORD.

## The first sign-in

admin@example.com with NC_ADMIN_PASSWORD; then turn on invite-only sign-up under Account → App Settings.

## Start it

On a Servera installation: New Project → Template → NocoDB, or `servera add -t nocodb`.
