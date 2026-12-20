# Grafana on Servera

Dashboards and alerts for your metrics, logs and traces, with its data in SQLite.

- Category: Monitoring
- License: AGPL-3.0
- Website: https://grafana.com
- Template: https://github.com/servera-build/servera/tree/main/templates/grafana
- Deployed and checked on a test server every night.

## What it creates

- Grafana: on its own domain (`grafana/grafana:13.4`)

Generated for it: GF_SECURITY_ADMIN_PASSWORD.

## The first sign-in

admin with GF_SECURITY_ADMIN_PASSWORD. Change it after signing in.

## Start it

On a Servera installation: New Project → Template → Grafana, or `servera add -t grafana`.
