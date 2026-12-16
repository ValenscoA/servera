# 0074. The servera-build organization

- **Status:** Accepted (the move itself is planned)
- **Date:** 2026-12-16

## Context

Servera's repository belongs to a personal account. An iPhone app (ADR 0075) and a push relay
for its notifications come next, each with a release cycle of its own, and 1.0 will promise that
the API, the CLI and `servera.ts` keep working. The names people type and installations pull
(the repository, the Go module, the images) should settle before that promise, not after.

`servera` and `servera-dev` are taken on GitHub. `servera-build` is free and matches the domain,
`servera.build`.

## Decision

A GitHub organization, `servera-build`, holds three repositories:

| Repository | What | Released |
|---|---|---|
| `servera-build/servera` | this repository, moved: control plane, agent, dashboard, CLI, docs, templates | weekly release candidates, then monthly |
| `servera-build/ios` | the iPhone app (ADR 0075) | through the App Store, on its own versions |
| `servera-build/push` | the push relay (ADR 0075) | deployed by the project |

The iPhone app lives apart: its versions follow App Store review rather than Servera's tags, it
needs Xcode and macOS runners, and someone who writes Swift should not have to build a Go
repository. Its contract with Servera is the OpenAPI document each release publishes
(`/api/v1/openapi.json`, ADR 0046); the app knows the oldest Servera it supports.

### Moving this repository

GitHub moves the repository with its issues, pull requests, Discussions, stars and forks, and
redirects the old addresses, the API's included. It does not move container packages: images
stay where they were published. So:

1. **Old images stay, public, for good.** Installations pin their images by digest, and their
   databases and functions run images by name; all of them keep pulling from
   `ghcr.io/tayfunerbilen/servera-*`. Nothing published there is deleted.
2. **New releases publish to `ghcr.io/servera-build/servera-*`.** A release's `images.txt` names
   the new images, so the dashboard's Upgrade button moves an installation without knowing about
   the move. `upgrade.sh` rewrites `SERVERA_*_IMAGE` settings that name the old registry, and the
   installer and upgrade script default to the new one.
3. **Release feed.** The default `SERVERA_RELEASES_URL` becomes the organization's. Installations
   still on the old one reach it through GitHub's redirect, which the upgrade-path test checks
   before the move is announced.
4. **Signatures.** Images are signed by the release workflow's identity, which names the
   repository. Verification accepts both identities until every release still supported was
   signed by the new one.
5. **Go module** `github.com/tayfunerbilen/servera` becomes `github.com/servera-build/servera`, in
   one commit and in the same release as the move.
6. **Addresses** in the docs, the README, the docs site, issue templates and scripts point to the
   organization. `docs.servera.build` (GitHub Pages) needs its DNS record to point to
   `servera-build.github.io`, and `get.servera.build` (a redirect rule) to the new raw address.

### Order

1. The organization is created and this repository transferred, by its owner.
2. The same day, one release candidate carries the module path, the image registry, the release
   feed, the scripts and the addresses, after the upgrade-path test passes from the previous
   release with the old names on the VM.
3. The DNS record and the redirect rule are changed; the docs site and the installer are checked.
4. The iPhone app and the push relay start in their repositories.

## Alternatives considered

- **The app in this repository** (`apps/ios`): one pull request could change the API and the app
  together. Its releases would share tags with the server's, its CI would need macOS runners on
  every change, and Swift contributors would clone the Go code. The OpenAPI contract keeps the two
  apart cleanly enough.
- **Staying on the personal account**: the app and the relay could live there too. A project with
  contributors, a paid relay later, and a team that may grow is better held by an organization:
  roles, owners besides one person, and a name that is the project's.
- **Moving after 1.0**: the image names, module path and feed would then change under the
  stability promise.

## Consequences

- Images live under two owners from the move on; the old ones are never removed.
- Contributors' forks and clones keep working through redirects; local remotes are best updated.
- An Apple developer account for the app is the organization's decision too: a company account
  (with a D-U-N-S number) if the relay is to be paid for, as the App Store names the seller.
