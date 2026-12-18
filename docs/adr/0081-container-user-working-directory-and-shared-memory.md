# 0081. A service's user, working directory and shared memory

- **Status:** Accepted
- **Date:** 2026-12-18

## Context

A service's container ran as its image's user, in its image's working directory, with Docker's
64 MB `/dev/shm`. Compose files set all three (`user`, `working_dir`, `shm_size`), and the importer
(ADR 0038) could only list them as not carried. Some apps need them:

- headless browsers (Crawl4AI, Playwright, Browserless) run out of shared memory at 64 MB and crash
  on larger pages, unless told to use `/tmp` instead;
- images that run as root by default but are meant to run as a given UID, so their files on a
  volume belong to it (`user: "1000:1000"`);
- one image for several services, each starting in its own directory.

Changing an image for any of these meant a Dockerfile, which a template or an imported file cannot
ask of its user.

## Decision

Three deploy settings, each unset by default, so nothing changes for a service that does not set
them:

- **`deploy.user`**: the user the container runs as, a name or numeric ID with an optional
  `:group`, as Docker's `--user` takes. Anything else is refused.
- **`deploy.workingDir`**: an absolute path the container starts in.
- **`deploy.shmSizeMB`**: the size of `/dev/shm`, up to 16384 MB.

They apply to everything Servera runs from the service's image: its replicas, its pre-deploy
command and its cron runs. A function (ADR 0067) runs its runtime's launcher, which keeps its own
user and directory; shared memory still applies.

The Compose importer carries the three. A `user` that is not a name or ID (an unset
`${UID}:${GID}` reads as `:`) or a relative `working_dir` is listed as not carried, as before. A
service that becomes a managed database keeps the managed image's own user and directory.

On a database, changing the user or directory takes the project's admin, as changing its image or
start command does (ADR 0042): both decide who owns its data.

**Security.** None of this widens what a container may do. A different user is no more than the
image's own user, often root, already was; `no-new-privileges`, the dropped `NET_RAW` and the
process limit stay. Shared memory is a `tmpfs` counted against the container's memory, so a memory
limit still bounds it.

## Alternatives considered

- **Leave them to a Dockerfile.** That is what the import note said. It rules out templates and
  imported files for these apps, and asks for a build where an image would do.
- **Allow only numeric IDs.** Safer to parse, but images name their users (`node`, `www-data`), and
  Docker resolves names inside the image without any risk to the host.
- **A fixed larger `/dev/shm` for every service.** It costs memory for the services that do not need
  it, and still might not be enough for those that do.

## Consequences

- Crawl4AI and similar templates could drop their `/tmp` workaround; they keep it for now, as it
  works on agents older than this release.
- An agent older than this release ignores the three settings: the service runs as before until its
  server is upgraded.
- Setting one recreates the service's containers, as any change to what runs does.
