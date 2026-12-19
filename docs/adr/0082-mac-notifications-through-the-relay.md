# 0082. Mac notifications through the relay

- **Status:** Accepted (extends ADR 0077)
- **Date:** 2026-12-19

## Context

The Mac app shared the iPhone app's code but not its notifications. It watched each installation's
projects every 20 seconds and posted its own local notifications when a service's state changed:
only two kinds (a deploy went live; a deploy failed or a service crashed), and only while the app
ran. A backup that failed, a server running out of disk, a cron run that failed or a certificate
about to expire never reached the Mac, though the iPhone receives every event in the installation's
catalog (ADR 0077) and chooses which.

Two ways were weighed: a live event stream from the installation to the Mac while the app runs, or
the iPhone's own path through Apple's push service. The stream needs no Apple setup but stops when
the app does; the person asked for notifications that arrive with the app closed.

## Decision

The Mac gets its notifications exactly as the iPhone does (ADR 0077), with three differences.

- **The relay sends under the Mac app's topic.** Apple delivers a token only under its own app's
  bundle id. A grant now says which app its token belongs to: `app` is `ios` (the default, so
  apps from before keep working) or `mac`, kept with the grant, and the relay sends a Mac's
  notifications under `build.servera.mac` (`PUSH_APNS_MAC_TOPIC`). The team's one APNs key sends
  for both apps. Live Activities stay the iPhone's: the relay refuses a Mac's grant there.
- **The Mac is a production client in every build.** It is signed with Developer ID in every
  configuration, and a Developer ID profile holds only the production push environment, so the
  Mac always asks for production grants.
- **The keys live where the Mac's extension can read them.** The notification service extension
  (`build.servera.mac.notifications`) opens what arrives, as the iPhone's does. The app and the
  extension share a Keychain group in the data protection keychain for the notification keys and
  grants only; the Mac's device tokens stay in the login keychain where every earlier build kept
  them, so turning this on signs no one out.

The installation needs no change: a Mac registers through `/devices/current/notifications` like a
phone, with the same catalog, choices and test. Where the relay is on for an installation, the
Mac's own watching stays quiet for it, so nothing is said twice; elsewhere it keeps working as
before.

The Mac's settings show the catalog as the iPhone does. Opening them the first time asks macOS for
permission and turns notifications on once, with the installation's defaults; after that the
switch is the person's.

## Consequences

- The Mac app now carries Developer ID provisioning profiles (the app's with push, the
  extension's for the Keychain group), registered as App IDs `build.servera.mac` and
  `build.servera.mac.notifications`. A release needs both profiles installed; they follow the
  Developer ID certificate's expiry and are renewed with it.
- The relay must run a version that knows `app` before a Mac turns notifications on; an older
  relay would take the Mac's grant for an iPhone's, Apple would refuse the topic, and the grant
  would be dropped.
- Server-side, nothing changes: the catalog, the sealing and the delivery are the iPhone's.
