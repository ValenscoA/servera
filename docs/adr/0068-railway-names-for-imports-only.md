# 0068. Railway's names for imported projects only

- **Status:** Accepted
- **Date:** 2026-12-15

## Context

Every service got Railway's variable names beside Servera's (`RAILWAY_PUBLIC_DOMAIN`,
`RAILWAY_SERVICE_ID` and the rest) and answered to `<name>.railway.internal` beside
`<name>.servera.internal`, so that apps imported from Railway kept working unchanged. A project
created in Servera got them too: a dozen variables named after another product in every service's
list, for no app that reads them. Servera works like Railway; it is not tied to it. Railway's names
are there so that a project can move from Railway easily, and for nothing more.

## Decision

1. **Railway's names belong to projects imported from Railway.** The importer marks the project
   (`projects.railway_compat`), and only a marked project's services get the `RAILWAY_*` variables
   and the `.railway.internal` private names. Every other project has only Servera's names.
2. **It is not a setting.** Nothing turns it on or off: the dashboard and the API do not show it.
   A project moved by hand uses Servera's names, which hold the same values.
3. **Projects that exist keep what their apps use.** The migration marks a project imported before
   the mark existed: the audit entry of its import, the description the importer gives it, or a
   service with a Railway private name kept as an alias (`networking.aliases`, which only the
   importer sets). Every other project loses the names at its services' next deploy; their private
   names change with the next plan.

A service's aliases (its Railway private name when that differs from its slug) stay, bare and under
`.servera.internal`; under `.railway.internal` only in a marked project.

## Alternatives considered

- **A project setting, on for imports.** Asks every user about a product they may never have used,
  for the rare app moved by hand that still reads `RAILWAY_*`; renaming those reads is the better fix.
- **Keep them everywhere.** The cost is clutter in every variable list and the suggestion that
  Servera depends on Railway.
- **Mark every existing project.** Safe for anything moved by hand, but it keeps the clutter in
  every project made before this change.

## Consequences

- New projects show only `SERVERA_*` variables and `.servera.internal` names.
- An app moved from Railway by hand, rather than with the importer, that reads `RAILWAY_*` or calls
  `*.railway.internal` must switch to the `SERVERA_*` names and `.servera.internal`.
