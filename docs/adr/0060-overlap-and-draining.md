# 0060. Overlap and draining

- **Status:** Accepted
- **Date:** 2026-12-15

## Context

One setting, `drainSeconds`, meant two things: how long the previous deployment kept running after
the switch, and how long a stopping replica had between SIGTERM and SIGKILL. The dashboard called it
Overlap. Railway has both, `overlapSeconds` and `drainingSeconds`, and an import or a `railway.json`
with both lost one.

## Decision

1. **Two settings.** `deploy.overlapSeconds` (0 to 3600) is how long the previous deployment runs
   after the new one is live; `deploy.drainSeconds` is the time between SIGTERM and SIGKILL (at least
   10 seconds, as before).
2. **Unset, the overlap is the draining time**, which is what the one setting did: nothing changes
   for a service until someone sets an overlap, and no running container is recreated by the upgrade.
3. **The overlap is the replacing deployment's.** The setting just deployed decides how long the
   previous one stays, so a new overlap applies to the deploy that brings it.
4. `railway.json`'s `overlapSeconds` and Railway's service setting of the same name are imported.

## Consequences

- Settings → Deploy shows Overlap and Draining apart; config as code and the API take both.
