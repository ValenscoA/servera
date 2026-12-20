# Mattermost on Servera

Team chat with channels, threads, calls and integrations, on Postgres.

- Category: Communication
- License: MIT
- Website: https://mattermost.com
- Template: https://github.com/servera-build/servera/tree/main/templates/mattermost
- Deployed and checked on a test server every night.

## What it creates

- Mattermost: on its own domain (`mattermost/mattermost-team-edition:12.2.0`)
- Postgres: managed database (`postgres:18`)

Generated for it: POSTGRES_PASSWORD.

## The first sign-in

The first account created is the system admin; after it, people join by invitation. Its image is for x86-64 servers only.

## Start it

On a Servera installation: New Project → Template → Mattermost, or `servera add -t mattermost`.
