# 0084. A person's picture

- **Status:** Accepted
- **Date:** 2026-12-20

## Context

People were shown by their initials everywhere: the account menu, members, the workspace page,
the audit log, and the same places in the iPhone and Mac apps. A person should be able to show
their own picture instead, in every one of those places, without it spilling out of the circle it
sits in.

Workspaces and projects already carry a logo (ADR 0042): a square PNG or JPEG, stored with the
record, served at an address versioned by its upload.

## Decision

**A picture is a person's own, kept as a logo is.** `users` holds `avatar`, `avatar_type` and
`avatar_updated_at`. The picture is a square PNG or JPEG, 16 to 1024 pixels a side and at most
256 KiB, checked from its bytes (never SVG). `PUT /me/avatar` sets it and `DELETE /me/avatar`
removes it, from a dashboard session or a paired app, as the name is changed; the audit log
records both.

**Every client sends a square.** The dashboard and the apps crop the chosen image to a square
from its centre and send it at 256 pixels as JPEG, which keeps a photograph far under the limit.
The server refuses anything not square rather than cropping it.

**It is named wherever the person is.** `User` (`/me`), `Member` and the audit log's actor carry
`avatar`, the address `/api/v1/users/{id}/avatar?v=<upload time>`. The address changes with every
upload, so the picture is cached for good. Anyone signed in to the installation may read a
picture, as they may see the name beside it. Without one, the initials show, in the same circle.

**It fills its circle.** Every place draws the picture as the initials' circle, cropped to it
(`object-cover`), so a picture is never larger than the circle and never leaves a gap in it.

## Consequences

- Pictures live in the database with the rest of the account: a backup of the installation
  carries them; 256 KiB a person at most.
- A picture is only ever square, so it fits any round or square place the clients may add later.
- Other places that show people (the authors of change sets, an invitation's sender) still show
  names only; they can take the address the same way.
