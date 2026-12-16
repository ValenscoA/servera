# 0076. Keeping only the latest previous data of a database on each server

- **Status:** Accepted (amends ADR 0032's "kept until the person discards it")
- **Date:** 2026-12-17

## Context

A takeover (ADR 0032, ADR 0033) gives the standby's volume to the database and keeps the lost
server's volume, detached, as `<name>-previous-<date>`: when the lost server comes back, the commits
it took that never reached the standby are still in it. ADR 0032 kept that copy until the person
removed it by hand, and the guide said Servera never removes it on its own.

The 72-hour soak on three servers (`scripts/takeover-soak-test.sh`) took a database over about
once every four rounds. Every takeover left a 600–900 MB copy on the server it left; after one day
the Hetzner server held 58 of them, 37 GB, and two earlier runs had stopped on "the disk is 90%
full". A database that changes servers often in production fills its servers the same way, quietly,
until the disk is full and the database itself is at risk.

## Decision

- **On each server, only the latest previous data of a database stays.** When a takeover leaves a
  new copy, the older copies of the same database in the same environment on the same server are
  deleted. The newest copy is the one that can hold commits no other copy has: an older copy's
  data was followed by everything the database did after it, on the server that took over.
- **A superseded copy is a deleted volume like any other** (ADR 0039): its data stays on the server
  for the volume clean-up's grace period (a day), in which an administrator can still copy it out by
  hand, and is then removed.
- **The rule runs after every takeover and on each hourly clean-up pass**, so an installation
  upgraded with copies already piling up is brought down to one per server within the hour.
- A copy is recognised by what only a takeover makes: a volume with no service, named
  `<name>-previous-YYYYMMDD-HHMM`. The latest is the one with the newest date in its name.

## Alternatives considered

- **Delete every previous copy after N days.** A copy matters right after a takeover and while the
  lost server is being looked at; a fixed age would remove the one copy that still could hold
  something, on a database that has not moved since.
- **Keep one copy per database, across servers.** A database that alternates between two servers
  would lose the copy on one of them at the next takeover, while that server's data is the newest
  it holds.
- **Keep them all and warn.** The disk alert already warns, too late: it fires when the copies
  have already filled the disk.

## Consequences

- A database taken over repeatedly holds at most one previous copy per server it has run on.
- The High availability setting lists the copies left; a superseded one leaves the list at once.
- The guide's "Servera never removes it on its own" becomes "keeps the latest on each server".
- Verified by `TestSupersedePreviousDataKeepsTheLatestPerServer` (three copies on one server: the
  newest kept; another server's, another database's and a database's own volume untouched), and by
  the soak on real servers, whose disks stay level across takeovers.
