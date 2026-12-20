# Leantime on Servera

Project management for non-project-managers, with tasks as lists, boards and timelines, goals, ideas and time tracking, on MySQL.

- Category: Productivity
- License: AGPL-3.0
- Website: https://leantime.io
- Template: https://github.com/servera-build/servera/tree/main/templates/leantime
- Deployed and checked on a test server every night.

## What it creates

- Leantime: on its own domain (`leantime/leantime:3.18.0`)
- MySQL: managed database (`mysql:8.4`)

Generated for it: LEANTIME_ADMIN_PASSWORD, LEAN_SESSION_PASSWORD, MYSQL_ROOT_PASSWORD.

## The first sign-in

admin@example.com (LEANTIME_ADMIN_EMAIL) with LEANTIME_ADMIN_PASSWORD. Leantime installs from a page that makes whoever opens it first the owner, so the template installs it from Leantime's console before Leantime answers on its domain (the owner, the company LEANTIME_COMPANY and a first project), and the install page is never open. These variables are read on the first deploy only, so change the email and password in Leantime afterwards. Invite people under Users; the invitation emails need an SMTP server (LEAN_EMAIL_USE_SMTP and the other LEAN_EMAIL_SMTP_* variables).

## Start it

On a Servera installation: New Project → Template → Leantime, or `servera add -t leantime`.
