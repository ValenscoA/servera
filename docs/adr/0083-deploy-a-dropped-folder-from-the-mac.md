# 0083. Deploy a dropped folder from the Mac

- **Status:** Accepted
- **Date:** 2026-12-19

## Context

A person with a project on their disk (a static page, a Next.js app, a repository with a Compose
file and two dozen services) should get it running by dragging its folder, or a zip of it, onto the
Mac app: onto the projects page for a new project, or onto a project for its current environment.
Nothing on the way should need a repository, a template or the CLI.

The installation can already deploy a source archive: `servera up` packs a directory into a
gzipped tar and sends it to `POST /services/{id}/uploads` (1 GiB at most), and the build node
builds it as it builds a repository. Compose files are imported by `POST /projects/{id}/compose`;
a Compose service with `build:` is created without a source and waits for its repository.

Three things had to be decided: where the dropped files are understood, what happens between the
drop and the first deploy, and what of the folder leaves the Mac.

## Decision

**The Mac reads the drop; nothing leaves it before the person confirms.** As the drag hovers, the
app checks that it carries one folder or one `.zip`; anything else is refused before it is
dropped. On the drop the app reads the folder (or the zip's entries, unwrapping a zip whose
entries share one top folder) and makes a plan, then shows it: what will be created, how each
service is built, what is left out and why. **Deploy** starts it; the default button, so a simple
drop costs one key. The plan is never carried out without that confirmation.

**What the folder becomes**, the first rule that matches:

An app is what a Dockerfile or Railpack builds, by Railpack's own detection rules: a lone
`index.php`, `main.py`, `main.go` or `start.sh` is an app as much as a `package.json` is.

1. **A Compose file at its root** (`compose.yaml`, `compose.yml`, `docker-compose.yaml`,
   `docker-compose.yml`): the file is imported as an import from Compose is, and each service
   with `build:` gets its build context from the folder: the context directory is packed and
   uploaded to that service, with the file's `dockerfile` as its Dockerfile.
2. **Several apps** under `apps/`, `services/` or `packages/` (a directory with a Dockerfile, a
   `package.json` with a `start` script, `requirements.txt`, `pyproject.toml`, `go.mod`,
   `Gemfile`, `composer.json` or `Cargo.toml`): one service per app. A repository that is a
   workspace (`pnpm-workspace.yaml`, `workspaces` in its `package.json`, `turbo.json`, `nx.json`)
   uploads whole, with each service's root directory set to its app; otherwise each app's own
   directory is uploaded.
3. **One app at its root** (the same markers): one service from the whole folder.
4. **Only static files** (an `index.html` at the root or in `public/`, `dist/`, `build/` or
   `site/`): one service with the static builder.
5. **Nothing recognised**: the plan says how to run it is not clear and offers what it can (the
   static builder when there is HTML anywhere); it is not deployed as it is.

The builder is never chosen by the Mac beyond that: an app is built by Railpack, or by its
Dockerfile when it has one, on the build node, as a repository is.

**What leaves the Mac.** Packed as `servera up` packs (the `.gitignore`, `.dockerignore` and
`.serveraignore` patterns honoured), and never, whatever those files say: `.git`,
`node_modules`, `.DS_Store`, build output and caches (`.next`, `.turbo`, `.vercel`, `.cache`,
`__pycache__`, `.venv`, `venv`, `target`), and secrets: `.env` files (but `.env.example` and
`.env.sample`), private keys (`*.pem`, `*.key`, `*.p12`, `id_rsa*`, `id_ed25519*`). The values in a
root `.env` are offered as the services' variables instead, listed in the plan and chosen there. A
pack above 1 GiB is refused before anything is created; one above 250 MB is shown with its size.

**What the apps read is asked before they deploy.** The keys an `.env.example` (or `.env.sample`,
`.env.template`, `.env.dist`) names that the `.env` does not give, a Prisma schema's `env()`, and a
Compose file's `${VAR}` without a default are listed in the plan with a field each; an example's
value is shown as a hint and never used. Left empty, a variable is not set. An address the folder
cannot give (`DATABASE_URL`, `REDIS_URL`, `MYSQL_URL`, `MONGO_URL` and the like) is offered a
database of its kind instead (by the name, the example's scheme or Prisma's provider), created
first and referenced (`${{Postgres.DATABASE_URL}}`), one of each kind for every app that wants it.

**A clone builds from its repository.** When the folder is a clone (its `.git/config` names an
`origin`) of a repository the installation can build from (`GET /git/repos`), the plan offers it
first: the services are connected to it, on the branch checked out, with each app's directory as
its root, and redeploy on every push. The plan says that what deploys is the repository's, not the
files on the Mac, and warns when this Mac's branch is not where origin's was last fetched. The
files can still be uploaded instead. A repository the installation cannot reach is said so, and the
files are uploaded.

**Uploads honour the root directory.** A deployment from an upload builds from the service's
root directory, as one from a repository does, so a workspace's app builds inside the whole
workspace. A service without a source may have a root directory.

**Errors are shown where they are found.** While dragging: not a folder or a zip, several items,
a project the person may not change. In the plan: too large, nothing recognised, secrets left out,
Compose warnings. While creating: each step's failure with Retry, keeping what was created. During
the build: on the canvas, as any failed deploy.

## Consequences

- A project starts from a folder with no repository behind it, so it does not redeploy on its
  own: a new version is another drop, `servera up`, or connecting a repository later.
- The zip reader and the packer live in the Mac app (the app is sandboxed and cannot run `tar` or
  `ditto` on what it is given), so a zip is read only for its stored and deflated entries, up to
  1 GiB unpacked and 100,000 entries.
- The plan is read on the Mac, the build decided on the build node: a folder the Mac calls an app
  may still fail to build, and says so on the canvas with its logs and diagnosis.
- Always asking costs a key per drop. A setting to skip the plan for single-service drops can come
  later without changing the rest.
