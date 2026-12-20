# Memos on Servera

A lightweight, self-hosted notes stream in Markdown, on Postgres.

- Category: Productivity
- License: MIT
- Website: https://usememos.com
- Template: https://github.com/servera-build/servera/tree/main/templates/memos
- Deployed and checked on a test server every night.

## What it creates

- Memos: on its own domain (`neosmemo/memos:26.11.3`)
- Postgres: managed database (`postgres:18`)

Generated for it: POSTGRES_PASSWORD.

## The first sign-in

The first account made on the sign-up page is the admin. Others can sign up until you turn on "Disallow user registration" in Settings.

## Start it

On a Servera installation: New Project → Template → Memos, or `servera add -t memos`.
