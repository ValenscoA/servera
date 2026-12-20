# BookStack on Servera

Documentation organised as shelves, books and pages, on MariaDB.

- Category: Content
- License: MIT
- Website: https://www.bookstackapp.com
- Template: https://github.com/servera-build/servera/tree/main/templates/bookstack
- Deployed and checked on a test server every night.

## What it creates

- BookStack: on its own domain (`lscr.io/linuxserver/bookstack:v26.12-ls304`)
- Admin setup: private (`lscr.io/linuxserver/bookstack:v26.12-ls304`)
- MariaDB: managed database (`mariadb:11.8`)

Generated for it: BOOKSTACK_ADMIN_PASSWORD, BOOKSTACK_APP_KEY, MYSQL_ROOT_PASSWORD.

## The first sign-in

admin@example.com (BOOKSTACK_ADMIN_EMAIL) with BOOKSTACK_ADMIN_PASSWORD. BookStack starts with the published admin@admin.com / password; its Admin setup service replaces that admin with these as soon as BookStack has set up its database, then exits. It does so on the first deploy only, so change the email and password in BookStack afterwards, not in the variables.

## Start it

On a Servera installation: New Project → Template → BookStack, or `servera add -t bookstack`.
