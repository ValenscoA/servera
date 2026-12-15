# Signing in with an identity provider

Settings → **Sign-in** lets people sign in with an account they already have: Google, Microsoft
Entra, Okta, Keycloak, Authentik, GitLab or any other OpenID Connect provider, or GitHub through the
installation's GitHub App ([ADR 0065](../adr/0065-sign-in-with-an-identity-provider.md)). Only the
installation's administrators see this page.

## Adding a provider

1. Register Servera with the provider as a web application. It asks for a **redirect URI**: copy
   it from Settings → Sign-in (`https://<your panel>/api/v1/auth/sso/callback`). The provider gives
   you a **client ID** and a **client secret**.
2. Settings → Sign-in → **Add Provider**: the name on the button ("Google"), the provider's
   **issuer** (`https://accounts.google.com`, `https://login.microsoftonline.com/<tenant>/v2.0`,
   `https://<keycloak>/realms/<realm>`), the client ID and the secret. Servera asks the provider for
   its configuration before it saves, so a mistyped issuer is caught here.
3. The sign-in page now offers **Continue with <name>**.

The secret is stored encrypted and never shown again; leave it empty when you edit the provider to
keep it.

## Who gets in

- **Someone with a Servera account** signs in to it when the provider confirms the same e-mail
  address. The first time links the provider's account to it; after that the provider's own id finds
  it, even if the address changes.
- **Someone new** needs an invitation for their address: they choose **Join with <name>** on the
  invitation (or simply sign in), and the account is made with the invitation's workspace and role.
- **A domain can join without invitations**: set the provider's **E-mail domains**
  (`example.com`) and **Without an invitation, join** a workspace, with a role. Anyone the provider
  signs in with an address of those domains gets an account in that workspace.
- **E-mail domains** alone limit who may sign in with that provider at all.
- An address the provider does not say it checked is refused: anyone could put someone else's
  address on an account. Microsoft Entra does not say so at all; for it, tick **Trust its e-mail
  addresses**, which only makes sense when you control who has an account in the tenant.

Two-step sign-in is the provider's job here: Servera does not ask for its own code after a provider.

## Staying signed in

A session started through a provider lasts **a day**. After that the sign-in page sends the browser
back to the same provider on its own, which usually signs them in again without a word; someone the
provider shut out is out of Servera within a day. Removing someone from a workspace takes effect at
once, as always. Signing out forgets the provider, so the next sign-in is a choice.

## Providers only

Settings → Sign-in → **Only through identity providers** turns passwords off for everyone except the
installation's administrators, who keep theirs so a provider that is down or misconfigured never
locks the installation. The sign-in page then shows the providers, with **Sign in with a password**
folded away below them. Removing the last provider turns passwords back on.

## GitHub

**GitHub** as a provider uses the installation's GitHub App, so there is nothing to register. An app
created by v0.1.0-rc.17 or later is ready. An older app needs two changes on GitHub (the app's
settings):

- **Callback URL**: add the redirect URI above.
- **Permissions → Account permissions → Email addresses: Read-only**, then save: GitHub asks people
  to allow it the first time they sign in.

## Not here yet

SAML, provisioning from the provider (SCIM), and mapping the provider's groups to workspace roles.
