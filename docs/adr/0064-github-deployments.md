# 0064. Deployments on GitHub

- **Status:** Accepted
- **Date:** 2026-12-15

## Context

Servera told GitHub about a deployment with a commit status: `servera/<service> (<environment>)`,
pending then success or failure, linking the dashboard. Vercel and Railway also use GitHub's own
deployments: the repository lists each environment's latest deployment with its address, and a pull
request offers **View deployment**. A failed build said only that it failed: why, and what the build
printed, were in the dashboard.

## Decision

1. **A check run replaces the commit status on GitHub**, with the same name, so a branch rule that
   requires the status is met by the check. It says Building, then Live, Failed or Cancelled
   (superseded too), with a summary and a link to the deployment. GitLab, Gitea and Forgejo keep
   commit statuses (ADR 0044).
2. **A service with a domain is also a GitHub deployment**, in the environment
   `<environment> – <service>`: several services of one project are several environments, which one
   "Production" could not show. Its success carries the address (the first domain that is one name),
   GitHub marks the previous one inactive, and a closed pull request's preview goes inactive.
   GitHub is told not to wait for the commit's checks (`required_contexts: []`): Servera already
   decided to deploy. Services without a domain only get the check: they have no address to show.
3. **The app asks for Checks and Deployments: write.** Apps created before ask the owner to add them
   (Settings → Git → Update Permissions) and each installation to accept. Until then GitHub answers
   403, and the deployment is a commit status as before; the refusal is remembered for an hour per
   repository, so a permission granted later is picked up without a restart. A personal access token
   cannot create check runs and falls back the same way.
4. **A failed build's log reaches GitHub only when the project chooses it, and only for a private
   repository**: everyone who can read the repository reads its checks, which for a public one is
   everyone, and for a private one may be more people than can see the project. Only the last 50
   lines, with the values Servera knows to be secret masked: sealed variables, variables named like
   secrets, connection strings with a password. The rest of the build's output is shown as it is,
   and the setting says who reads it.
5. **Servera's own checks are not CI.** Wait for CI leaves out `servera/…` check runs as it left out
   the statuses: one service's deployment of a commit must not hold another's.
6. Each deployment's reports go out in order (building before live), one deployment at a time,
   asynchronously; GitHub being slow or down delays nothing else.

## Alternatives considered

- **Build logs streamed into the check run**: what people see changes with every update, and each
  update is a request against the installation's 5,000 an hour, which a project with many services
  spends quickly. The check's text is also capped at 65,535 characters.
- **Logs on by default for private repositories**: a build's output is the app's to decide, and a
  secret printed by mistake cannot be taken back from GitHub. Off unless chosen.
- **Checks and statuses both**: every deployment twice in the pull request's list.

## Consequences

- Existing installations keep commit statuses until the app's permissions are updated on GitHub.
- GitHub creates an environment per service and environment in the repository's settings.
- The masking is a safeguard, not a guarantee: a secret the build derives or prints in another form
  is shown, which is why the setting is off by default.
