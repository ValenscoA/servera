# Metabase on Servera

Business intelligence: dashboards and questions over your databases.

- Category: Analytics
- License: AGPL-3.0
- Website: https://www.metabase.com
- Template: https://github.com/servera-build/servera/tree/main/templates/metabase
- Deployed and checked on a test server every night.

## What it creates

- Metabase: on its own domain (`metabase/metabase:latest`)
- Postgres: managed database (`postgres:18`)

Generated for it: POSTGRES_PASSWORD.

## The first sign-in

Its setup page makes the first visitor the admin: finish it right after deploying.

## Start it

On a Servera installation: New Project → Template → Metabase, or `servera add -t metabase`.
