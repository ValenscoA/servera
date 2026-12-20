# Vikunja on Servera

Tasks and projects as lists, boards, Gantt charts and tables, on Postgres.

- Category: Productivity
- License: AGPL-3.0
- Website: https://vikunja.io
- Template: https://github.com/servera-build/servera/tree/main/templates/vikunja
- Deployed and checked on a test server every night.

## What it creates

- Vikunja: on its own domain (`vikunja/vikunja:2.8.0`)
- Postgres: managed database (`postgres:18`)

Generated for it: POSTGRES_PASSWORD, VIKUNJA_SERVICE_SECRET.

## The first sign-in

Starts closed: no sign-up page. Make your account in a shell: servera ssh -s Vikunja, then ./vikunja user create -u you -e you@example.com (it asks for the password) and ./vikunja user set-admin --admin you; add other people the same way, or set VIKUNJA_SERVICE_ENABLEREGISTRATION to true to let them sign up.

## Start it

On a Servera installation: New Project → Template → Vikunja, or `servera add -t vikunja`.
