# Ghost on Servera

Publishing for blogs and newsletters, on MySQL 8.4.

- Category: Publishing
- License: MIT
- Website: https://ghost.org
- Template: https://github.com/servera-build/servera/tree/main/templates/ghost
- Deployed and checked on a test server every night.

## What it creates

- Ghost: on its own domain (`ghost:6`)
- MySQL: managed database (`mysql:8.4`)

Generated for it: MYSQL_ROOT_PASSWORD.

## The first sign-in

Open /ghost right after deploying and create the owner account; whoever does it first owns the site.

## Start it

On a Servera installation: New Project → Template → Ghost, or `servera add -t ghost`.
