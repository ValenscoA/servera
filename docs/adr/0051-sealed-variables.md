# 0051. Sealed variables

- **Status:** Accepted
- **Date:** 2026-12-15

## Context

A variable is encrypted at rest, but anyone who can open the service, the CLI or the API with a
member's rights reads its value, and a copy of the environment (a pull request preview above all,
which runs code from a branch) takes every value along. A payment provider's live key or a signing
secret should reach the app and nobody else. Railway has sealed variables for this: deployments get
the value, nothing shows it, copies leave it out, and sealing cannot be undone.

The value can leave by more than one door: a variable's own value, the resolved value of another
variable that references it (`URL=https://u:${{API_KEY}}@…`, or `${{api.API_KEY}}` in another
service), shared variables, a config file pulled with `servera config pull`, and every copy of an
environment.

## Decision

1. **A variable can be sealed; sealing cannot be undone.** `seal` in the variables patch seals keys
   set in the same patch (in the same transaction, so a new secret is never stored unsealed) or
   already set. Service and shared variables alike. A sealed variable can be given a new value, which
   stays sealed, and can be deleted.
2. **Deployments get the value; the API never returns it.** A sealed variable is listed with its
   name, `sealed: true` and an empty value. The resolver records which resolved values reached a
   sealed variable at any depth of references, in this service or another, and the API leaves those
   out of `resolved` and names them in `sealed`. The deployment path resolves as before.
3. **Copies leave it out.** Copying an environment, and so a pull request preview, takes every
   variable but the sealed ones; a restore of a database into a new service (point-in-time recovery)
   keeps the source's sealed credentials sealed, as it is the same database.
4. **Config files leave it alone.** `servera config pull` does not write sealed variables, and
   `apply` neither sets nor prunes them: their values cannot be compared, and a file must not undo a
   seal. They are set in the dashboard, with `servera variable set --seal` or the MCP tool's `seal`.
5. **The dashboard shows it as sealed.** No reveal or copy; **Replace Value** instead of Edit; **Seal…**
   with a confirmation that says it cannot be undone, offered for values that are not a whole
   reference (a reference's secret lives where it points). Variables that reference a sealed one show
   a lock. Edit as Text leaves sealed variables out and never deletes them.

## Consequences

- A container still has the value in its environment: anyone with the terminal, `servera ssh` or a
  pre-deploy command can print it, as on Railway. Sealing keeps the value out of Servera's own
  surfaces and copies, not out of the app.
- `servera run` and `servera shell` do not receive sealed values, as they take what the API returns.
- A preview whose app needs a sealed value starts without it; give the preview its own (test) value.
- Sealing is recorded in the audit log with the keys, never the values.
