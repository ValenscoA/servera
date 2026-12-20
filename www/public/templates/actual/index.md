# Actual Budget on Servera

Personal budgeting with envelope budgets, synced across your devices.

- Category: Finance
- License: MIT
- Website: https://actualbudget.org
- Template: https://github.com/servera-build/servera/tree/main/templates/actual
- Deployed and checked on a test server every night.

## What it creates

- Actual Budget: on its own domain (`actualbudget/actual-server:26.12.0`)

Generated for it: nothing.

## The first sign-in

Whoever opens it first sets the server password, and it cannot be set from a variable: open its domain and set yours right after deploying. If someone got there first, reset it with servera ssh -s "Actual Budget" -- node /app/scripts/reset-password.js and check its budgets.

## Start it

On a Servera installation: New Project → Template → Actual Budget, or `servera add -t actual`.
