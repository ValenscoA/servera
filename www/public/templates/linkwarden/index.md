# Linkwarden on Servera

Bookmark manager that keeps a copy of every page, with collections, tags and search, on Postgres and Meilisearch.

- Category: Productivity
- License: AGPL-3.0
- Website: https://linkwarden.app
- Template: https://github.com/servera-build/servera/tree/main/templates/linkwarden
- Deployed and checked on a test server every night.

## What it creates

- Linkwarden: on its own domain (`ghcr.io/linkwarden/linkwarden:v2.17.0`)
- Postgres: managed database (`postgres:18`)
- Meilisearch: private (`getmeili/meilisearch:v1.13.3`)

Generated for it: MEILI_MASTER_KEY, NEXTAUTH_SECRET, POSTGRES_PASSWORD.

## The first sign-in

The first account made on its sign-up page is the admin. Make it right after deploying, then close sign-up with NEXT_PUBLIC_DISABLE_REGISTRATION=true.

## Start it

On a Servera installation: New Project → Template → Linkwarden, or `servera add -t linkwarden`.
