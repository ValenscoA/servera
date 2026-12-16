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

## Reaching the installation

The phone talks to the installation's own address, as the dashboard does, so it needs to reach it:
over the internet, or on a VPN such as Tailscale for a private installation. Nothing about your
projects goes through any other server.
