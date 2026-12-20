# Joplin Server on Servera

Sync server for the Joplin notes apps, with sharing and multiple users, on Postgres.

- Category: Productivity
- License: Joplin Server Personal Use License
- Website: https://joplinapp.org
- Template: https://github.com/servera-build/servera/tree/main/templates/joplin-server
- Deployed and checked on a test server every night.

## What it creates

- Joplin Server: on its own domain (`joplin/server:3.7.6`)
- Postgres: managed database (`postgres:18`)

Generated for it: DEFAULT_ADMIN_PASSWORD, POSTGRES_PASSWORD.

## The first sign-in

admin@localhost with DEFAULT_ADMIN_PASSWORD; change the email in your profile after signing in. Sign-up stays off (SIGNUP_ENABLED); make accounts for people in its admin pages, and point the Joplin apps at this service's domain to sync.

## Start it

On a Servera installation: New Project → Template → Joplin Server, or `servera add -t joplin-server`.
