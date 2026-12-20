# Healthchecks on Servera

Cron job and background task monitoring that alerts you when a ping is late, on Postgres.

- Category: Monitoring
- License: BSD-3-Clause
- Website: https://healthchecks.io
- Template: https://github.com/servera-build/servera/tree/main/templates/healthchecks
- Deployed and checked on a test server every night.

## What it creates

- Healthchecks: on its own domain (`healthchecks/healthchecks:v5.0.3`)
- Postgres: managed database (`postgres:18`)

Generated for it: HC_ADMIN_PASSWORD, HC_SECRET_KEY, POSTGRES_PASSWORD.

## The first sign-in

admin@example.com with HC_ADMIN_PASSWORD. Sign-up is closed, as it needs an email server; set EMAIL_HOST and the other EMAIL_* variables for email alerts.

## Start it

On a Servera installation: New Project → Template → Healthchecks, or `servera add -t healthchecks`.
