# 0053. Automatic image updates in a window

- **Status:** Accepted
- **Date:** 2026-12-15

## Context

ADR 0029 pins every image deployment to a digest and checks every six hours whether the tag moved;
a newer image waits for someone to press Update. A tag that moves usually carries security fixes,
and a service nobody looks at for weeks never gets them. Railway updates images by itself inside a
maintenance window. Updating by itself must not mean "at any moment": a restart in the middle of the
day, or a database on an image that cannot open its data, is worse than a late patch.

## Decision

1. **Opt-in per service and environment, with a window.** `source.autoUpdate` holds the days (none:
   every day) and the start and end hour, in UTC. An end before the start runs past midnight and
   counts as the day it began; start equal to end is the whole day. Without it, nothing changes.
2. **Same tag only.** An automatic update takes the newer image the tag names, the one Update would
   deploy. Moving to another tag (a new minor or major version) stays a choice: it can change
   behaviour, and for databases it is a different operation (ADR 0027).
3. **The control plane applies it.** Every five minutes it looks at the known updates whose service's
   window is open and deploys the newest image with trigger `image-auto-update`, through the same path
   as Update, so a database is checked first and refused if the image cannot open its data.
4. **Once per image.** The update records the digest it tried before starting. A deployment that
   fails or is refused is not tried again until the tag moves on; the failure goes out as any failed
   deployment's does. Retrying a broken image every five minutes all night would only churn.
5. **A pin is a choice.** A digest written in the settings is never moved by an automatic update
   (Update by hand still moves it).
6. **The window is not a deploy setting.** It is read from the settings as they are and left out of
   pending changes: saving it needs no deploy.

## Consequences

- Updates start within five minutes of a window opening; a window shorter than that may be missed.
- The window is in UTC; the dashboard shows the browser's own time beside it.
- A service whose newer image keeps failing stays on its image until someone looks: the failed
  deployment is the signal.
