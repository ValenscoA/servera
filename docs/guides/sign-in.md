# Signing in with an identity provider

Settings → **Sign-in** lets people sign in with an account they already have: Google, Microsoft
Entra, Okta, Keycloak, Authentik, GitLab or any other OpenID Connect provider, or GitHub through the
installation's GitHub App ([ADR 0065](../adr/0065-sign-in-with-an-identity-provider.md)). Only the
installation's administrators see this page.

## Adding a provider

Settings → Sign-in → **Add Provider**, then pick the provider. The dialog shows where to register
Servera there and copies the **redirect URI** for you
(`https://<your panel>/api/v1/auth/sso/callback`); the provider gives back a **client ID** and a
**client secret**. Servera asks the provider for its configuration before it saves, so a mistyped
address is caught there. The sign-in page then offers **Continue with <name>**.

### Google

1. In Google Cloud, open [Credentials](https://console.cloud.google.com/apis/credentials). In a new
   project Google first asks for the **OAuth consent screen** (Google Auth Platform): an app name
   and a support address are enough. Choose **Internal** for a Google Workspace where only your
   organization signs in, **External** otherwise.
2. **Create credentials → OAuth client ID**, application type **Web application**.
3. Under **Authorized redirect URIs**, add the redirect URI.
4. Paste the client ID and secret into Servera. Nothing else: the issuer is Google's.

### Microsoft Entra ID

1. In the Microsoft Entra admin center, open
   [App registrations](https://entra.microsoft.com/#view/Microsoft_AAD_RegisteredApps/ApplicationsListBlade)
   → **New registration**. Supported account types: this organizational directory only.
2. Redirect URI: platform **Web**, the redirect URI.
3. From the app's **Overview**, copy the **Directory (tenant) ID** and the **Application (client)
   ID**. Under **Certificates & secrets → New client secret**, copy the secret's **Value**.
4. In Servera, give the tenant ID (or your tenant's domain), the client ID and the secret. A shared
   tenant (`common`, `organizations`) is refused: anyone with a Microsoft account could sign in.

Entra never says whether an address was checked, so Servera trusts the addresses of the one tenant
you named; only add a tenant whose accounts you control.

### Okta

1. In the Okta Admin Console: **Applications → Create App Integration → OIDC - OpenID Connect**,
   **Web Application**.
2. **Sign-in redirect URIs**: the redirect URI.
3. Under **Assignments**, give the app to the people or groups who may sign in.
4. In Servera, give your Okta domain (`example.okta.com`), the client ID and the secret.

### Keycloak

1. In your realm: **Clients → Create client**, type OpenID Connect, with **Client authentication**
   on.
2. **Valid redirect URIs**: the redirect URI.
3. Copy the secret from the client's **Credentials** tab.
4. In Servera, give Keycloak's address (`https://auth.example.com`), the realm, the client ID and
   the secret.

### Another OpenID Connect provider

Authentik, GitLab, Auth0, Zitadel and the rest: register Servera as a web application (sometimes
called a confidential client) with the redirect URI, and give Servera its **issuer**: the address
that comes before `/.well-known/openid-configuration` in the provider's discovery URL, such as
`https://gitlab.com` or `https://auth.example.com/application/o/servera/`.

The secret is stored encrypted and never shown again; leave it empty when you edit the provider to
keep it.

## Who gets in

- **Someone with a Servera account** signs in to it when the provider confirms the same e-mail
  address. The first time links the provider's account to it; after that the provider's own id finds
  it, even if the address changes.
- **An account with two-step sign-in, or an administrator's,** is never opened by an address
  alone: a provider would skip its second step. Its owner signs in with the password and code once,
  then chooses **Connect** next to the provider in **Settings → Account**; from then on the provider
  signs them in.
- **Someone new** needs an invitation for their address: they choose **Join with <name>** on the
  invitation (or simply sign in), and the account is made with the invitation's workspace and role.
- **Someone with an account and a new invitation** joins its workspace the next time they sign in
  through a provider, which has just confirmed the address the invitation is for; the dashboard says
  which workspaces they joined. Already signed in, they find it in the workspace menu.
- **A domain can join without invitations**: set the provider's **E-mail domains**
  (`example.com`) and **Without an invitation, join** a workspace, with a role. Anyone the provider
  signs in with an address of those domains gets an account in that workspace.
- **E-mail domains** alone limit who may sign in with that provider at all.
- An address the provider does not say it checked is refused: anyone could put someone else's
  address on an account. Microsoft Entra does not say so at all, so a Microsoft provider trusts its
  tenant's addresses. For another provider that does not say so, tick **Trust its e-mail
  addresses**, which only makes sense when you control who has an account there.

Two-step sign-in is the provider's job here: Servera does not ask for its own code after a provider.

## Staying signed in

A session started through a provider lasts **a day**. After that the sign-in page sends the browser
back to the same provider on its own, which usually signs them in again without a word; someone the
provider shut out is out of Servera within a day. An API token or a `servera login` made in such a
session expires within 30 days, so it does not outlast the provider's say for long. Removing someone from a workspace takes effect at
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
