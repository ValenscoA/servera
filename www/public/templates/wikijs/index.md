# Wiki.js on Servera

A wiki with a visual and a Markdown editor, versioned pages and search, on Postgres.

- Category: Content
- License: AGPL-3.0
- Website: https://js.wiki
- Template: https://github.com/servera-build/servera/tree/main/templates/wikijs
- Deployed and checked on a test server every night.

## What it creates

- Wiki.js: on its own domain (`ghcr.io/requarks/wiki:2`)
- Postgres: managed database (`postgres:18`)

Generated for it: POSTGRES_PASSWORD.

## The first sign-in

No admin is made for you: open its domain right after deploying and finish the setup page with an admin email, a password and the site URL (https:// and the domain), then sign in. Whoever finishes it first becomes the admin.

## Start it

On a Servera installation: New Project → Template → Wiki.js, or `servera add -t wikijs`.
