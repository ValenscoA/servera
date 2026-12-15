# Variables and references

A service's variables are encrypted at rest and set in its containers at deploy. Edit them in the
service's **Variables** tab (one at a time, or all at once with **Edit as Text** in `.env` form);
**shared variables**, which every service of an environment receives, are in the project's
Settings. A service variable with the same name as a shared one wins. Changes apply on the next
deploy: [review and deploy them](changes.md) together, with a note.

## Sealed variables

**Seal** a variable (its menu → **Seal…**) when its value should reach the app and nobody else: a
payment provider's live key, a signing secret ([ADR 0051](../adr/0051-sealed-variables.md)).

- Deployments, cron runs and pre-deploy commands get the value as before.
- Nobody reads it again: the dashboard shows **Sealed**, and the CLI, the MCP tools and the API
  return its name without the value. A variable that references a sealed one keeps its own value
  visible (the reference), but not its resolved value; it shows a lock.
- Copies of the environment, and so pull request previews, leave it out; give a preview its own
  test value. A database restored to a point in time keeps its sealed credentials sealed.
- **Replace Value** sets a new value, which stays sealed. Sealing cannot be undone: delete the
  variable and add it again to start over.
- **Edit as Text** does not list sealed variables and never deletes them; a line with a sealed
  name replaces its value.
- `servera config pull` leaves sealed variables out of the file, and `apply` does not change them.

From the CLI: `servera variable set STRIPE_KEY --stdin --seal` (the value from standard input, so it
is not in your shell's history). Through the API, `seal` in the variables patch.

A sealed value is still in the container's environment: anyone who can open the service's terminal
can print it.

## References

A value can include other variables, as on Railway:

| Write | For |
| --- | --- |
| `${{NAME}}` | the service's own variable, or one Servera provides it |
| `${{shared.NAME}}` | a shared variable |
| `${{Postgres.DATABASE_URL}}` | another service's variable, by its name (or its slug) |

References are resolved at deploy, recursively; a reference to something that does not exist, or a
circle of references, becomes empty and is listed as a warning above the variables.

**An app waits for the services it references.** When a database an app's variables reference is
itself being deployed (a template or an import starts both at once, or the database is redeployed),
the app's deployment waits for it to go live before it starts, and before its pre-deploy command
runs: its log says "Waiting for Postgres to go live". Apps deployed together as one
[change set](changes.md) wait the same way for each other: with `API_URL=http://${{api.SERVERA_PRIVATE_DOMAIN}}`
in web, Deploy starts api first and web once api is live. Apps that reference each other, directly
or through others, do not wait for one another. A service that is live, failed or stopped is not
waited for, and none longer than ten minutes.

**Type `$` in a value** to pick a reference instead of remembering it: the list holds every variable
the value can use, the service's own first, then the shared ones and every other service's, with
the ones Servera provides. Keep typing to narrow it (`pgs` finds Postgres, `dburl` finds
`DATABASE_URL`), move with the arrow keys, and insert with Enter or Tab; Escape closes the list.
The `{}` button in the field does the same. References are highlighted where they are written, and
one that points at nothing in the environment is marked in amber.

## What Servera provides

Every service also receives, without defining them: `SERVERA_SERVICE_ID` and `_NAME`,
`SERVERA_PROJECT_ID` and `_NAME`, `SERVERA_ENVIRONMENT_ID` and `_NAME`, `SERVERA_PRIVATE_DOMAIN`
(its name on the private network), `SERVERA_PUBLIC_DOMAIN` once it has a domain, the TCP proxy's
address once it has one, and a bucket's credentials. A project imported from Railway also gets
Railway's names for these (`RAILWAY_*`), so its apps keep working
([ADR 0068](../adr/0068-railway-names-for-imports-only.md)). They are listed under the variables as **provided by Servera**,
and can be referenced like any other (`${{api.SERVERA_PRIVATE_DOMAIN}}`).
