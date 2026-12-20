# GlitchTip on Servera

Error tracking that works with Sentry's SDKs, with uptime monitoring, on Postgres and Redis.

- Category: Monitoring
- License: MIT
- Website: https://glitchtip.com
- Template: https://github.com/servera-build/servera/tree/main/templates/glitchtip
- Deployed and checked on a test server every night.

## What it creates

- GlitchTip: on its own domain (`glitchtip/glitchtip:7`)
- Postgres: managed database (`postgres:18`)
- Redis: managed database (`valkey/valkey:9`)

Generated for it: GLITCHTIP_SECRET_KEY, POSTGRES_PASSWORD.

## The first sign-in

The first account to sign up is the admin; sign-up closes after it.

## Start it

On a Servera installation: New Project → Template → GlitchTip, or `servera add -t glitchtip`.
