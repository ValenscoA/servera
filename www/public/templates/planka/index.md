# Planka on Servera

Kanban boards for projects and teams, with real-time updates, attachments and notifications, on Postgres.

- Category: Productivity
- License: PLANKA Fair Use License
- Website: https://planka.app
- Template: https://github.com/servera-build/servera/tree/main/templates/planka
- Deployed and checked on a test server every night.

## What it creates

- Planka: on its own domain (`ghcr.io/plankanban/planka:2.3.1`)
- Postgres: managed database (`postgres:18`)

Generated for it: DEFAULT_ADMIN_PASSWORD, PLANKA_SECRET_KEY, POSTGRES_PASSWORD.

## The first sign-in

admin or admin@example.com (DEFAULT_ADMIN_USERNAME, DEFAULT_ADMIN_EMAIL) with DEFAULT_ADMIN_PASSWORD. Planka has no sign-up page; make accounts for people in its admin settings. It applies these variables on every start, so the password is the variable: change it there and redeploy. While DEFAULT_ADMIN_EMAIL is set, that account cannot be edited or deleted in Planka. Its licence allows personal and internal use, not a paid service for others.

## Start it

On a Servera installation: New Project → Template → Planka, or `servera add -t planka`.
