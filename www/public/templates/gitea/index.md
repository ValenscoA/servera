# Gitea on Servera

Git hosting with pull requests, issues and CI, on Postgres.

- Category: Developer tools
- License: MIT
- Website: https://about.gitea.com
- Template: https://github.com/servera-build/servera/tree/main/templates/gitea
- Deployed and checked on a test server every night.

## What it creates

- Gitea: on its own domain (`gitea/gitea:1`)
- Postgres: managed database (`postgres:18`)

Generated for it: GITEA_ADMIN_PASSWORD, GITEA_INTERNAL_TOKEN, GITEA_SECRET_KEY, POSTGRES_PASSWORD.

## The first sign-in

gitadmin with GITEA_ADMIN_PASSWORD. The installer is locked and sign-up is closed: add people in Site Administration → User Accounts.

## Start it

On a Servera installation: New Project → Template → Gitea, or `servera add -t gitea`.
