# WordPress on Servera

Websites and blogs with themes and plugins, on MySQL 8.4.

- Category: Publishing
- License: GPL-2.0
- Website: https://wordpress.org
- Template: https://github.com/servera-build/servera/tree/main/templates/wordpress
- Deployed and checked on a test server every night.

## What it creates

- WordPress: on its own domain (`wordpress:7`)
- MySQL: managed database (`mysql:8.4`)

Generated for it: MYSQL_ROOT_PASSWORD.

## The first sign-in

The installer belongs to whoever opens the domain first: finish it right after deploying.

## Start it

On a Servera installation: New Project → Template → WordPress, or `servera add -t wordpress`.
