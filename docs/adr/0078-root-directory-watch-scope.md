# 0078. A push deploys a service with a root directory only when it changes that directory

- **Status:** Accepted
- **Date:** 2026-12-18

## Context

A service built from a repository can set a root directory (a monorepo's `apps/api`) and watch
paths (patterns a push must touch to deploy it). Without watch paths every push to the branch
deploys the service. In a monorepo that means every service rebuilds and restarts on every push,
whichever part of the repository changed: the project's own site (`www/`, served by Servera)
redeployed on each push to `servera-build/servera`.

Everything a build reads comes from the root directory. The agent builds with the root directory as
the context, reads the Dockerfile and its `.dockerignore` only from inside it (`containedPath`),
reads `railway.json` / `railway.toml` from it, and removes symlinks that point out of the source.
So a push that changes nothing under the root directory cannot change what the build produces.

Railway evaluates watch paths from the repository root and does not narrow anything by the root
directory; its users add `/apps/api/**` by hand. Servera's watch paths keep that meaning (the
importer copies Railway's patterns as they are).

## Decision

When a service has a root directory and **no** watch paths, Servera treats it as if its watch path
were `/<root directory>/**`: a push deploys it only when a changed file is under that directory.

- Watch paths, when set, are used as they are, as before. They can still reach outside the root
  directory (`/packages/shared/**`) for whoever wants that.
- A root directory that is empty, `.` or `/` is the whole repository: every push deploys, as before.
- When the changed files cannot be listed (a repository outside GitHub without a compare API, an API
  error, more than 300 changed files), the commit deploys, as it does with watch paths.
- Both paths that start push deployments apply it: GitHub and Git server webhooks, and the poller
  that catches pushes a webhook missed. The poller does not deploy a commit the webhook skipped
  (it remembers it), and lists changes on Gitea and Forgejo through their compare API: without
  either it deployed every push there half a minute after the webhook skipped it, which also broke
  watch paths on those hosts.
- Manual deploys, redeploys and Deploy Changes are not affected.
- The dashboard's watch paths setting says what applies when it is empty.

## Alternatives considered

- **Keep Railway's behaviour** (every push deploys until watch paths are set). Familiar to people
  moving from Railway, but it rebuilds services that cannot have changed, and few people notice
  until their builds queue up.
- **Fill in the watch path when a root directory is set**, in the dashboard and the importer. The
  setting would show what applies, but services made before, through the API or the CLI, would
  keep deploying on every push, and changing the root directory later would leave a stale pattern.

## Consequences

- Monorepo pushes rebuild only the services whose directory changed, which saves build time and
  avoids restarting services that did not change.
- A service that relied on every push to redeploy it (to pick up a newer base image, say) now
  redeploys only on changes under its root directory. Redeploy, or a watch path of `/**`, keeps the
  old behaviour.
- The rule depends on builds reading nothing outside the root directory. A future build feature that
  reads from elsewhere in the repository (a shared folder, submodules) must add those paths to the
  default scope.
