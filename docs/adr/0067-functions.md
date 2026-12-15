# 0067. Functions

- **Status:** Accepted
- **Date:** 2026-12-15

## Context

Some code does not deserve a repository: a webhook receiver, a cron job that calls an API, a small
JSON endpoint in front of a database. Railway's Functions run one TypeScript file on Bun, edited in
the dashboard and live in seconds, and people moving to Servera use them. Serverless platforms
promise more than the editor, though, and that promise is what people mean by the word:

1. nothing runs, and nothing is held, while nobody calls the code;
2. more copies run when more requests come, without a setting per load;
3. the first request after a quiet spell is answered, not refused, and soon;
4. the code is the whole deliverable: no image, no build, no server to think about.

Servera runs on the user's own servers, mostly one to a handful of VPSes without nested
virtualisation, under Docker. Whatever runs functions has to be made of those parts, keep every
existing service feature working for them (domains, variables, the private network, logs, metrics,
cron, rollbacks, change sets, environments, previews), and be safe when several workspaces share
servers.

## Decision

### A function is a service whose source is code

A function is an app service with a third source type, `code`, beside `repo` and `image`. It is not
a separate kind of thing: every feature a service has, a function has, and nothing is built twice.

- **The code is a small set of files**: one file by default (`index.ts`, `main.py`, `main.go`, …),
  more when needed (a `requirements.txt`, a `go.mod`, a helper module), at most 1 MiB in all and
  100 files. Something bigger is a repository: **Convert to Repository** pushes the files to a new
  Git repository and switches the service to it, which Railpack then builds like any other.
- **Files are stored content-addressed**, as a bundle per hash, deduplicated across deployments,
  environments and change sets. The service's config names its runtime and its bundle's hash, so a
  draft, a change set, a deployment and a rollback each point at exact code, and the config history
  shows when the code changed.
- **Saving deploys.** A save is a deployment like any other: it can wait in a change set, it shows in
  the deployment list with the files' diff, and rolling back returns the previous files.

### Runtimes are images we publish

Each runtime is an image, `servera-function-<runtime>:<runtime version>-<revision>`, built from
`images/functions/<runtime>` and versioned apart from Servera like the edge (ADR 0063): multi-arch,
signed, published by a release only when its tag is new. A security fix is a new revision. A function
names its runtime version and keeps it until someone picks another; the dashboard offers the newer
one.

Every image carries the same small launcher (Go), which knows three things: how to **prepare** the
code (install its dependencies), how to **serve** it, and how to **run** it once. The runtimes and
their conventions:

| Runtime | HTTP handler | Dependencies |
|---|---|---|
| Bun | `export default { fetch(req) }`, or the code's own `Bun.serve` | versions in import specifiers |
| Node | `export default { fetch(req) }` (an adapter turns it into a server) | `package.json` |
| Deno | `export default { fetch(req) }`, or `Deno.serve` | `npm:` and `jsr:` specifiers |
| Python | `def handler(request)`, or an ASGI or WSGI `app` | PEP 723 inline metadata or `requirements.txt`, with uv |
| Go | `func Handle(w http.ResponseWriter, r *http.Request)`; the launcher writes `main` | `go.mod` |
| PHP | one file, served by FrankenPHP | `composer.json` |

The three JavaScript runtimes share the web-standard `fetch` handler, so code moves between them.
Code that starts its own server on `PORT` is run as it is.

### No build: the agent delivers the files and prepares them once

A deployment does not build an image. The agent fetches the bundle from the control plane over its
authenticated channel, creates the runtime's container, copies the files into it through Docker's
archive API before starting it, and starts it. Nothing touches a registry, so a save is live in a few
seconds on every server the function runs on.

Dependencies are installed by a **prepare** step, a short container of the same image with network
access, whose output (the installed packages, Go's build) lands in a cache keyed by the hash of the
files that declare dependencies. The function's own containers mount that cache read-only and need
no network to start, so a cold start never waits for npm or PyPI and a registry outage does not
stop a function that was prepared before it. Prepare's output is the deployment's build log; if it
fails, the deployment fails and the previous one keeps running.

Caches are **per project and runtime** on each server, and only prepares use them: a running
function sees no cache at all, and a prepare reads only packages its own project's prepares wrote,
so one project cannot plant a package another one loads. A prepared copy is per project too.

Function containers run with a read-only root file system and a writable `/tmp`; a function that
needs a disk attaches a volume like any service.

### Triggers

- **HTTP**: a function with a domain, or only on the private network, answers requests.
- **Cron**: the service's cron schedule runs the code once (`run` mode: a `scheduled()` export, or
  the file's top level). A schedule says what to do when the previous run is still going: skip it
  (the default), wait, or run both.
- **Worker**: the code runs and keeps running.
- **Invoke**: `servera functions invoke`, the API and the MCP server call a function with a token,
  without exposing it on a domain.

### Serverless: a gateway in front of functions (phase 2)

Functions that may scale to zero are not reached by the edge directly. The edge sends their requests
to the **function gateway**, a reverse proxy inside the agent on its server, which knows each
function's instances on every server and does what the edge cannot:

- **It holds the first request** while an instance starts, then passes it on, so a cold start is a
  delay and never a failure: any method, any body, any client. (Sleeping previews answer the first
  visit with a redirect, which works only for a browser's GET; they move to the gateway too.)
- **It counts requests in flight** per instance, which is what scaling needs, and enforces each
  function's request timeout, its limit of concurrent requests per instance and the queue behind it.
- **It records every invocation**: status, duration, whether it was cold, and a request id the
  function's log lines carry. These are what the dashboard's Invocations view and metrics show.

An instance idles down in three steps, each function choosing the times:

| State | Entered after | Holds | First request |
|---|---|---|---|
| Running | a request | CPU and memory | at once |
| Paused | a short idle time, 1 minute by default | memory only (`docker pause`, the cgroup freezer) | target under 100 ms |
| Stopped | a long idle time, 15 minutes by default | nothing | target under 1 s |

A function with a minimum of one instance never stops; the default for a new function is zero.

**Scaling out** is the planner's: agents report each function's concurrency, and the planner keeps
the number of instances between the function's minimum and maximum (3 by default) so that each
instance stays under its target concurrency, adding quickly and removing slowly. **Scaling from
zero** is the gateway's: the planner gives every stopped function a home server that already holds
its container's definition, and that server's gateway starts it without asking the control plane.
A request reaching another server's gateway is forwarded to the home server.

### The developer's side

- **Dashboard**: a Code tab with a CodeMirror 6 editor, loaded only when opened: file tabs, ⌘S to
  save and deploy, unsaved changes marked, the function's variables offered as completions. A **Test**
  panel sends a request and shows the response beside that request's log lines. New functions start
  from templates per runtime: an HTTP API, a webhook receiver, a cron job.
- **CLI**: `servera functions new | list | pull | push [--watch] | logs | invoke`, Railway's
  commands with Servera's additions, and `servera functions dev`, which runs the function locally in
  the same runtime image.
- **MCP**: tools to create a function, read and change its code, and invoke it.
- **Railway import** brings Railway's Bun functions over as Bun functions.

### Phases

1. **Functions**: the `code` source, bundles, the Bun, Node and Python runtimes, prepare and its
   cache, HTTP, cron, worker and invoke, the editor and Test panel, the CLI, MCP and Railway import.
   Functions run like services: always on, with replicas.
2. **Serverless**: the gateway, cold starts held, the three idle states, scaling between a minimum
   and a maximum, limits, invocations and their metrics; sleeping previews move to the gateway.
3. **More runtimes**: Deno, Go, PHP; functions from a folder of a Git repository.
4. **Measure**: the targets below on real servers, and only then decide whether isolates are needed.

Each phase is released on its own. The targets a phase is not done without: the gateway adds under
2 ms at the median to a warm request; a paused function answers in under 100 ms; a stopped one in
under 1 s (Go after its first prepare); a save is live in under 3 s.

## Alternatives considered

- **Build an image per save.** The simplest model and the one every other service uses, but a build,
  a push and a pull per save, tens of seconds, and a registry in the path of a cold start. The files
  are small; copying them into a stock image is enough.
- **V8 isolates (workerd, Deno's edge runtime).** Cold starts of a few milliseconds and thousands of
  functions per server, but JavaScript and WebAssembly only, partial Node compatibility, a second
  execution model to operate, and workerd's own documentation says it is not, on its own, a sandbox
  for untrusted code, so it would need a container per workspace anyway. Phase 4 measures whether
  paused containers are fast enough; isolates come only if they are not.
- **A new process per request.** What "serverless" sounds like, and what no serverless platform does:
  starting a runtime per request is slow and wastes the work a warm instance keeps.
- **Knative or OpenFaaS.** Both bring Kubernetes or their own control plane, and duplicate what
  Servera already schedules, routes and observes.
- **Firecracker microVMs.** The strongest isolation, but they need KVM, which most VPSes do not
  expose to their guests.
- **One shared dependency cache per server.** Simpler, but a function could write a package another
  project's function then loads.

## Consequences

- Functions get every service feature on day one, and each later service feature reaches them
  without work.
- Servera publishes and maintains one image per runtime, with a revision for every security fix,
  through the pipeline the edge image already uses.
- The control plane stores bundles; a retention like the deployments' removes those no deployment,
  draft or change set points at.
- The agent gains a gateway on the request path of serverless functions. It has to be as robust as
  the edge: its own failure-mode tests (an agent restart with requests in flight, a server lost
  while it holds a cold start, a burst from zero) are part of phase 2.
- A function's code is visible to everyone who can see the service, as its variables' names are;
  secrets belong in variables, not in the code.
