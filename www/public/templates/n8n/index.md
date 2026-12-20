# n8n on Servera

Workflow automation with 400+ integrations, on Postgres.

- Category: Automation
- License: Sustainable Use License
- Website: https://n8n.io
- Template: https://github.com/servera-build/servera/tree/main/templates/n8n
- Deployed and checked on a test server every night.

## What it creates

- n8n: on its own domain (`n8nio/n8n:latest`)
- Postgres: managed database (`postgres:18`)

Generated for it: N8N_ENCRYPTION_KEY, POSTGRES_PASSWORD.

## The first sign-in

The first visit sets up the owner account: make it right after deploying.

## Start it

On a Servera installation: New Project → Template → n8n, or `servera add -t n8n`.
