# 0062. Connection pooling

- **Status:** Accepted
- **Date:** 2026-12-15

## Context

PostgreSQL gives every connection a process of its own, and 100 connections by default. Apps that
open many connections (serverless functions, many replicas, a pool per worker) run out of them long
before the database runs out of capacity. PgBouncer in transaction mode lets thousands of clients
share a few server connections. Railway leaves it to a template; Supabase and Neon put it in front of
every database.

## Decision

1. **PgBouncer runs beside the database, in a container of its own**, from Servera's Postgres image
   (ADR 0027), which installs it from apt.postgresql.org like the extensions. Not a second process in
   the database's container: that needs a supervisor, and switching it on or off would restart
   PostgreSQL.
2. **It shares the database container's network namespace** (Kubernetes' sidecar). It listens on
   port 6432 of the database's own address and reaches PostgreSQL on localhost. The service's private
   name already leads to that address from every server, for every port, through its address holder
   (ADR 0028): no new name, no new route, nothing for the mesh. The agent creates it again whenever
   the database container is new or has restarted, since a joined namespace does not follow a
   restart.
3. **It is not part of the deployment.** The switch is in the database's settings
   (`database.pooling`), read as saved: turning it on or off, or changing the pool size, starts or
   replaces only PgBouncer, at once, without a deploy, and PostgreSQL keeps running.
4. **Transaction mode, prepared statements on** (`max_prepared_statements`), so drivers that
   prepare (most do) work. Session features (`LISTEN`, session advisory locks, `SET` without `LOCAL`)
   do not, so apps opt in: `DATABASE_URL` stays direct, and `DATABASE_POOL_URL`, provided while the
   pooler is on, goes through PgBouncer. Migrations keep using `DATABASE_URL`.
5. **Every role signs in with its own password.** The database's superuser signs PgBouncer in and
   looks the others up (`auth_query` on `pg_shadow`), so a role created by the app works through the
   pooler too, and a rotated password needs only the redeploy rotation does anyway. The superuser's
   password reaches PgBouncer through its environment and lives only in the container's private
   `/tmp`.

## Alternatives considered

- **A pooler service on the canvas**, one per database: more visible, but a second service to place,
  name and keep next to its database, and a template rather than a setting.
- **PgBouncer inside the database container**: one container fewer; restarts the database to switch
  and needs a process supervisor.
- **Supavisor or PgCat**: poolers for many databases at once, with their own state; more than a
  database's own pooler needs.

## Consequences

- PgBouncer's settings beyond the pool size are Servera's; a database that needs others runs its own
  pooler as a service.
- After a standby takes over (ADR 0033), the pooler follows the database service it was switched on
  for; it is not moved to the standby.
- Agents need this release to run poolers; the setting waits for them.
