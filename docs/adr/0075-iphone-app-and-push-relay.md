# 0075. The iPhone app and its push relay

- **Status:** Accepted (pairing built; the app in beta on TestFlight, signed by the individual team; the relay to come)
- **Date:** 2026-12-16

## Context

People who run their apps on Servera want to see from their phone that a deploy went through, a
service is down or a disk is filling, and to act on it: redeploy, restart, roll back. Railway has
an app for this. Servera has no hosted service, so its app cannot be "the app of servera.com":
one app in the App Store has to serve every installation, each on its own servers and domain.

Notifications are the hard part. Apple delivers them (APNs) only to whoever holds the app
publisher's key, and that key cannot be handed to thousands of installations.

## Decision

### One app, paired with installations by QR code

- The app is **SwiftUI**, native in look and behaviour, in Servera's visual language. Its API
  client is generated from the OpenAPI document each release publishes (ADR 0046).
- **Pairing**: in the dashboard, Account → Devices → Connect a phone shows a QR code holding the
  installation's address, its id and a pairing code that works once, for two minutes. The app
  exchanges it for a **device token** and the dashboard lists the phone. The phone inherits the
  dashboard session's trust: no password, two-step code or SAML flow on the phone. The settings that
  need the dashboard take a paired app once it confirms the password ([ADR 0079](0079-paired-apps-confirm-the-password.md)).
- **Device tokens** are a kind of their own, not API tokens: listed with the account's sessions,
  revoked from there, kept in the iPhone's Keychain, and revoked with the rest when a password or
  two-step sign-in is reset or SCIM deactivates the account (ADR 0072, 0073).
- The installation's **id** identifies it, not its address, so a new domain does not look like a
  new installation. The app holds several installations and switches between them.
- **TLS**: the panel needs a certificate the iPhone trusts. An installation with internal TLS puts
  its certificate's fingerprint in the QR code and the app pins it.
- The app reads the installation's version and offers only what that version supports; it states
  the oldest Servera it works with.

### Notifications through a relay the project runs

- A small relay, `servera-build/push` (ADR 0074), open source, holds the app's APNs key and
  forwards notifications to Apple. Installations never see an APNs device token, and the relay
  never sees what a notification says.
- **Pairing with the relay**: the app registers its APNs token with the relay and gets back a
  **push grant**, a random secret; it hands the grant to the installation with a public key it
  generated. The installation sends the relay the grant and a payload encrypted to that key. The
  relay looks the grant up, forwards the ciphertext, and keeps no copy. The app's notification
  service extension decrypts it on the phone.
- So an installation can notify only the phones paired with it, the relay can rate-limit and
  revoke each grant, and the app revokes a grant when it unpairs.
- **Without the relay** everything but notifications works. An installation can name another
  relay (a fork, or someone who builds the app with their own key) in its settings.
- The relay may be paid for later (a free allowance, then a fee); it never holds data, so it can
  be.

### The first version

- **Watch**: projects, services and their state, live deploy logs, metrics, alerts.
- **Act**: redeploy, restart, roll back, acknowledge an alert; destructive actions ask for Face ID.
- **Extras**: a Live Activity for a deploy in progress, a status widget, approving a CLI sign-in.
- **Not yet**: the terminal, editing settings, the database browser.

### On the server

**Pairing (built):** `POST /api/v1/account/devices/pairing`, from a dashboard session only, returns
the QR code of a `servera://pair?url=…&id=…&code=…` link; the code is 160 random bits, kept only
as its hash, and works once for two minutes. The phone posts it to `POST /api/v1/devices/pair`
and gets a device token: a row of `api_tokens` of kind `device`, with the same ceiling the
session puts on tokens (30 days for one through an identity provider, ADR 0072).
`GET`/`DELETE /api/v1/account/devices` list and unpair phones. The dashboard offers pairing in
development builds until the app is in the App Store.

**Notifications (built, ADR 0077):** each phone sets its own, beside the installation's channels
(e-mail, Slack, webhooks, [alerts](../guides/alerts.md)), through `/devices/current/notifications`,
and the installation sends them through the relay. **Live Activities (built, ADR 0077):** a deploy
started on the phone follows on its Lock Screen, updated through the relay with the activity's
push token. **Widgets (built):** the installation's status on the Home Screen and Lock Screen, asked
with the phone's token.

**Approving a CLI sign-in (built):** `POST /cli/login/approve` takes a paired phone's token as well
as a dashboard session; any other API token is refused. A phone's token can already create tokens,
so this adds no power, only a way to use it; the app asks for Face ID first. The person still types
the code from the terminal, as in the dashboard, and the token the CLI receives expires no later than
the phone's.

## Alternatives considered

- **No notifications**, the app refreshing in the background: iOS runs background refresh when it
  chooses, so "your server is down" would arrive late or never.
- **Notifications only through the existing channels** (e-mail, Slack): the app would be a viewer,
  and the alert would not open the right screen.
- **Each installation with its own APNs key**: only possible for people who build and sign the
  app themselves; the App Store app cannot.
- **React Native**: Android with the same code, but widgets, Live Activities and the native feel
  need Swift anyway.

## Consequences

- The project runs a service. It holds no installation's data and nothing breaks without it, but
  "self-hosted only" now reads: Servera runs on your servers; the relay only carries encrypted
  notifications to Apple.
- App Store review needs a working installation: the app gets a demo mode, or the project keeps a
  demo installation with a reviewer account.
- The relay is a target: its key, its grants and its rate limits get the same care as the control
  plane, and their own threat model in its repository.
