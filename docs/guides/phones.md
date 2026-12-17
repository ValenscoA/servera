# Phones

The Servera app for iPhone and iPad ([servera-build/ios](https://github.com/servera-build/ios))
shows your projects and how their services are doing, from your pocket. It is in beta on TestFlight.

## Pair a phone

1. On the dashboard, open **Account** and, under **Phones**, choose **Connect a Phone**.
2. Scan the code with the phone's camera, or open the app and choose **Scan Code**. Without a
   camera, copy the link under the code and choose **Paste Link** in the app.
3. The app shows the installation's address. Connect only to an installation you signed in to and
   asked for a code.

The code works once and for two minutes. The dialog closes by itself when the phone is paired.

The phone gets a device token of its own, with your access. It is not one of your
[API tokens](api-tokens.md) and does not show among them.

## Unpair

Choose **Unpair** next to the phone under **Account → Phones**, or **Unpair** in the app's account
menu. Either signs the phone out at once.

## Approve a CLI sign-in

`servera login` shows a code. In the app, **Settings → CLI Sign-in** for the installation, type it:
the app shows the machine's name, its address and when it asked, and approves with Face ID or the
passcode. As in the dashboard, the code is typed, never followed from a link, so a code someone
sends you is a reason to stop. The token the CLI receives expires no later than the phone's own.

## Notifications

In the app, open **Settings → Phone notifications** and turn **Notifications** on. iOS asks for
permission the first time. The phone then receives what you choose there: by default every event
that is critical or a warning (a crash, a failed deploy or backup, a takeover, a triggered monitor),
and, if you administer the installation, a server going offline, a disk filling up or failing.
**Send** under *Send a test* checks the whole way.

Each phone sets its own notifications, for each installation it is paired with. A phone receives a
project's events only while you are a member of its workspace; removing you, or unpairing the
phone, stops them at once. **Account → Phones** on the dashboard says which phones have them on.

### How they travel

Apple delivers notifications only for the app's publisher, so they go through a small relay the
project runs at `relay.servera.build` ([servera-build/push](https://github.com/servera-build/push)). The relay never sees
what a notification says:

- When you turn notifications on, the phone makes a key for this installation and gives it the
  public half; the private half never leaves the phone.
- The installation seals each notification to that key. The relay and Apple carry only the sealed
  bytes and a placeholder, "New notification", which the app replaces with the real text on the
  phone.
- The relay holds, per phone and installation, Apple's token for the phone and a grant that lets
  the installation reach it. Unpairing drops the grant.

The installation sends to the relay over HTTPS, so it needs to reach `relay.servera.build` on
port 443. If it cannot,
or the relay is down, everything else works and notifications do not arrive; the dashboard's other
[channels](alerts.md) (e-mail, Slack, Telegram, webhooks) are unaffected. The design is
[ADR 0077](../adr/0077-phone-notifications.md).

## Reaching the installation

The phone talks to the installation's own address, as the dashboard does, so it needs to reach it:
over the internet, or on a VPN such as Tailscale for a private installation. Nothing about your
projects goes through any other server; notifications go through the relay sealed, as above.
