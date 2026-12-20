# Meilisearch on Servera

A fast, typo-tolerant search engine for your apps, behind a REST API and a master key.

- Category: Developer tools
- License: MIT AND BUSL-1.1
- Website: https://www.meilisearch.com
- Template: https://github.com/servera-build/servera/tree/main/templates/meilisearch
- Deployed and checked on a test server every night.

## What it creates

- Meilisearch: on its own domain (`getmeili/meilisearch:v1.60.1`)

Generated for it: MEILI_MASTER_KEY.

## The first sign-in

No sign-in: every request carries MEILI_MASTER_KEY or a key made with it. A new release needs MEILI_UPGRADE_DB=true for one start, after a backup.

## Start it

On a Servera installation: New Project → Template → Meilisearch, or `servera add -t meilisearch`.
