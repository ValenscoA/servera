# Dropping a folder on the Mac app

Drag a project's folder, or a `.zip` of it, from Finder onto the Mac app:

- onto the **Projects** page, anywhere: a new project, named after the folder;
- onto a **project card** on that page: added to that project's production environment (or its
  first);
- onto a **project's canvas**: added to the environment in view. A single Compose file
  (`.yml`/`.yaml`) dropped there is imported as before ([Compose](compose.md)).

While you drag, a target rises at the bottom of the window and reaches toward the pointer; a card
outlines itself when the pointer is over it. Something that cannot be deployed (a single image, a
PDF, several items at once) is refused before you let go, and the target says why.

Nothing leaves the Mac until you confirm. Letting go reads the folder and shows what it will become
([ADR 0083](../adr/0083-deploy-a-dropped-folder-from-the-mac.md)); **Deploy** (or Return) creates it.

## What a folder becomes

The first that matches:

| The folder has | It becomes |
| --- | --- |
| `compose.yaml`, `compose.yml`, `docker-compose.yaml` or `docker-compose.yml` at its root | The file's services, as an [import from Compose](compose.md) makes them; each service with `build:` gets its build context from the folder |
| Apps under `apps/`, `services/` or `packages/` (a Dockerfile, `package.json`, `requirements.txt`, `pyproject.toml`, `go.mod`, `Gemfile`, `composer.json`, `Cargo.toml` and the like) | One service per app. A workspace (`pnpm-workspace.yaml`, `workspaces` in `package.json`, `turbo.json`, `nx.json`) is uploaded whole, each service built from its app's directory |
| One of those at its root | One service from the whole folder |
| An `index.html` at its root, or in `public/`, `dist/`, `build/`, `site/`, `www/` or `docs/` | A static site |
| None of these | Nothing, until you choose: HTML anywhere can be served as a static site |

Apps are built as a repository is: by their Dockerfile, or by Railpack ([builds](builds.md)).

## What stays on the Mac

Never uploaded: `.git`, `node_modules`, build output and caches (`.next`, `.turbo`, `.vercel`,
`.cache`, `__pycache__`, `.venv`, `venv`, `target`, `.svelte-kit`, `.nuxt`, `.output`), `.DS_Store`,
anything your `.gitignore`, `.dockerignore` or `.serveraignore` leaves out, and secrets: `.env`
files (but `.env.example` and the like) and private keys (`*.pem`, `*.key`, `*.p12`, `id_rsa*`,
`id_ed25519*`). The plan lists what it left out.

The values in a `.env` file are offered as variables instead: the root's for every service, an
app's own for that app. Turn **Variables from .env** off to leave them out.

An upload may be up to 1 GB; larger folders are refused before anything is created.

## When something goes wrong

- **While creating**: each step shows; if one fails, what was created stays, and **Retry** carries
  on from the failed step.
- **While building**: the project opens as it does after any deploy, with the failed deploy, its
  log and its diagnosis on the canvas.

A project from a folder does not redeploy by itself: drop the folder again, run `servera up` in it
([CLI](cli.md)), or connect a repository to the service later.
