# 0071. Control-plane PostgreSQL major upgrades

- **Status:** Accepted
- **Date:** 2026-12-16

## Context

The control plane keeps its state in `servera-db`, the official `postgres:18-alpine` image, with the
`servera-db` volume mounted at `/var/lib/postgresql`. Since PostgreSQL 18 the image keeps a cluster
in a folder named after its major (`/var/lib/postgresql/18/docker`), so that two majors can sit side
by side for an upgrade.

A release whose stack named `postgres:19-alpine` would not open the data: PostgreSQL 19 finds no
cluster in `19/docker`, and the image refuses to make one next to another major's files (it takes
them for a forgotten upgrade) and exits. The upgrade would fail and roll back, and the control
plane could never move to a newer major. `upgrade.sh` backed the database up before an upgrade, but
never moved it across majors. 1.0 asks for this path to exist and to be tested before a release
needs it.

## Decision

1. **`upgrade.sh` moves the data when the new stack's database is a newer major.** It reads the
   running cluster's major (`PG_MAJOR` in `servera-db`) and the new stack's (`PG_MAJOR` of the image
   the new compose file names), before switching.
2. **A dump taken once Servera has stopped.** The control plane stops first, so nothing is written
   after the dump; then `pg_dump -Fc` and every table's exact row count. The new major's cluster is
   made by `upgrade.sh` itself, as the image's entrypoint would (`initdb` as `postgres`, the password
   from `.env`, password logins from the network), since the image will not make it; then the new
   major starts on it, the dump is restored with `--exit-on-error`, `ANALYZE`, and the counts are
   compared.
   Any difference stops the upgrade. The control-plane database is small (megabytes), so a dump and a
   restore take seconds; `pg_upgrade` would need both majors' binaries in one container.
3. **The previous major's folder is left as it was**, which is also the rollback: when the move or
   the new version fails, the previous stack starts its database on that folder, untouched since
   Servera stopped, and nothing needs restoring. The upgrade says the folder stays until it is
   removed by hand (`docker run --rm -v servera_servera-db:/d alpine rm -rf /d/18`).
4. **Never downward.** A release whose database is an older major than the running one is refused
   before anything changes: an older PostgreSQL cannot open the data.
5. **Tested on a real install** before a release moves the control plane to a new major, on a
   fresh Ubuntu VM with projects in the database: from `v0.1.0-rc.95` (PostgreSQL 18) to a build of
   the same code on PostgreSQL 19. The first attempt (before the cluster was made by hand) failed
   and rolled back to PostgreSQL 18 with every project; the second moved 53 tables, every row
   counted on both sides, with the first attempt's empty folder still there.

The control plane stays on PostgreSQL 18 for now (supported until November 2030); moving it is a
one-line change of the stack's image once a release wants it.

## Alternatives considered

- **`pg_upgrade --link`**: faster for large clusters, but needs the old and the new binaries in one
  container (an image of our own) and leaves a cluster that the old major can no longer open after
  the new one starts, which takes the simple rollback away.
- **Logical replication into the new major while the old one runs**: no downtime, but the control
  plane is down for seconds in an upgrade anyway, and it is much more to get right.
- **Pin `postgres:18` forever**: PostgreSQL 18 stops getting fixes in 2030.

## Consequences

- A release can move the control plane to a new PostgreSQL major by changing its stack's image; the
  upgrade moves the data, checked, and keeps a way back.
- The old major's files stay on disk after a move until removed; the control-plane database is
  small, so this costs little.
- Databases of apps (Servera's own PostgreSQL images) have their own major upgrades (ADR 0027).
