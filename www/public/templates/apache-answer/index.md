# Apache Answer on Servera

Q&A for a team or a community, with questions, answers, tags, votes and reputation, on Postgres.

- Category: Communication
- License: Apache-2.0
- Website: https://answer.apache.org
- Template: https://github.com/servera-build/servera/tree/main/templates/apache-answer
- Deployed and checked on a test server every night.

## What it creates

- Apache Answer: on its own domain (`apache/answer:2.0.3`)
- Postgres: managed database (`postgres:18`)

Generated for it: ANSWER_ADMIN_PASSWORD, POSTGRES_PASSWORD.

## The first sign-in

admin@example.com (ADMIN_EMAIL) with ANSWER_ADMIN_PASSWORD. Answer installs from a web wizard that anyone could finish first, so the template installs it from these variables before it serves on its domain, and the wizard is never open; a failed install exits and is tried again on the next start. The variables are read on the first deploy only, so change the email and password in your account settings afterwards. Sign-up is open but needs email verification: set an SMTP server in Admin → Advanced → SMTP, or turn sign-up off in Admin → Advanced → Login. The time zone starts as the image's Asia/Shanghai; change it in Admin → Appearance → Interface.

## Start it

On a Servera installation: New Project → Template → Apache Answer, or `servera add -t apache-answer`.
