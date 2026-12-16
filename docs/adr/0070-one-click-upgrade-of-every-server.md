# 0070. One click upgrades every server, and the dashboard stays with it

- **Status:** Accepted
- **Date:** 2026-12-16

## Context

ADR 0022 made upgrading a button: an upgrader container upgrades the control plane, then the
dashboard upgrades the other servers' agents. Tried on a fresh installation, it fell short:

- After **Check Now** found a release, the page said it was available but showed no **Upgrade**:
  the button's availability had been asked for before the check and was not asked again. Someone
  who had just installed Servera could not upgrade without reloading the page.
- The other servers needed a second button, and the browser drove them: closing the tab stopped
  them halfway.
- The page showed a single line while the upgrade ran, and after the restart a grey "Not checked
  yet": the restarted control plane had forgotten the release list, so the upgrade's end read as
  a step back.
- A release could stay unseen for six hours.

## Decision

1. **One upgrade, every server.** The dashboard records the upgrade it starts (`settings`,
   `upgrade_plan`). The new version, once it runs, waits for the upgrader to declare it healthy,
   then upgrades each other server's agent, one at a time, and records how it ended (done, or
   failed with which server and why). The browser no longer drives anything: the page may close.
   **Upgrade Servers** stays for servers left behind.
2. **One list of steps.** The page shows downloading, backing up, restarting Servera and the other
   servers, with a bar, from the upgrader's own step lines. While Servera restarts, the page keeps
   asking quietly: no error screens, and the session stays (it is in the database).
3. **The new version's dashboard says how it ended.** When another version answers, the page loads
   that version's dashboard; a page about to reload decides nothing. The new page shows a short
   celebration once, for an upgrade that ended in the last half hour and that this administrator has
   not seen: a check mark drawn in, a small burst, "Servera is on vX", the versions, the servers and
   how long it took, and **What's New**. Motion is left out for reduced motion.
4. **A restart forgets nothing.** The release list a check found is kept (`settings`, `release_feed`)
   and restored at start, image lists included, so a restarted Servera knows at once whether it is
   up to date and can upgrade.
5. **Releases are seen within the hour.** The check runs every hour instead of every six: one plain
   request, far inside GitHub's limit for unauthenticated clients. The button's availability is asked
   again whenever a newer release is found.
6. **Confirmation stays.** The password, and a current code with two-step sign-in on (ADR 0034).

An upgrade started by a release before this one runs as before: that release's page drives it,
and the new version, finding no plan, upgrades no other server by itself.

## Alternatives considered

- **Keep the browser driving the other servers.** Simpler, but an upgrade should not depend on a
  tab staying open.
- **Upgrade agents automatically after any control-plane upgrade, also from the command line.**
  The command line upgrades each server on purpose (`--agent-only`); doing it behind the
  administrator's back would surprise them.
- **Show the celebration from the old page.** The old page's code is the old version's; the new one
  should say what it is.

## Consequences

- One click and a password take every server to the new version; the result shows on Projects and
  Settings → Updates.
- The first upgrade with this experience is from the release that ships it to the next one: an
  upgrade to it is still shown by the previous release's page.
- `release_feed` holds the notes of the releases from the running one on (each capped at 20 KB).
