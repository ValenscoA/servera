# 0069. An update notice on Projects, and the running version's notes

- **Status:** Accepted
- **Date:** 2026-12-16

## Context

A newer release showed as a dot on the Settings tab (ADR 0021): an administrator learned of it only by
opening Settings → Updates. Releases come often, and an installation could fall several behind, or
miss a security fix, without anyone noticing. After an upgrade, the release notes were gone: Settings
→ Updates showed notes only while a newer release waited, so what the new version brought could not
be read once it ran.

## Decision

1. **A notice on Projects, for administrators.** When a newer release exists, the top of Projects
   says so, with the release's headlines (the bold leads of its notes' entries) and **Update**, which
   opens Settings → Updates. Members do not see it: they cannot upgrade. It does not show inside a
   project, and it does not start the upgrade itself: the upgrade restarts Servera, and its notes may
   say what to do first.
2. **Put aside until the next release.** **Not now** closes it for that release; a newer one shows it
   again. What an administrator closed is kept on the server per administrator
   (`settings`, `update_notice:<user>`), so another browser does not show it again.
3. **Some updates cannot wait.** Two releases behind or more, or a release whose notes have a
   Security section, cannot be put aside: the notice has no close button, turns to a warning, and
   says how far behind the installation is (one upgrade reaches the newest). The server refuses to
   put such a release aside (409).
4. **Every release's notes, and the running one's.** Settings → Updates shows the notes of each
   release an upgrade brings, newest first, and when up to date, the notes of the running version.
   The control plane keeps the release list it already fetched, not only the newest release.
5. **Once after an upgrade.** The control plane records the version it runs and the one before it
   (`settings`, `version_history`) at start. For two weeks after an upgrade, an administrator who has
   not read the new notes sees "Updated to vX" with its headlines and **What's New**; reading the
   notes in Settings → Updates, or closing it, ends it. A first install is not an upgrade.

Icons in the notice stand alone, without a tile behind them, as the dashboard's other notices.

## Alternatives considered

- **A banner on every page.** It would follow people into their projects, where they work; Projects
  is where an administrator looks at the installation as a whole.
- **Upgrade from the notice.** One click less, but it skips the release notes and the restart
  warning that Settings → Updates gives.
- **Remember dismissals in the browser.** Simpler, but every browser and device would show it again.
- **A count of releases behind on the Settings tab.** ADR 0021 left counts and red out on purpose:
  a dot plus the notice says enough.

## Consequences

- Administrators hear of a release the next time they open Projects, and cannot ignore an
  installation that falls two releases behind or a security fix.
- Release notes need a `### Security` heading when a release fixes a security issue; the notice
  depends on it.
- The version check's answer grows with the notes of every release behind (each capped at 20 KB).
