# 0054. Reading the audit log

- **Status:** Accepted
- **Date:** 2026-12-15

## Context

Every change made through the API has been written to `audit_log` since the first release (who,
which action, on what, with a little data), but nothing read it back. A team needs to answer "who
changed this variable", "who deleted that domain" and "what happened last night" without opening the
database. Railway offers an audit log to enterprise workspaces.

## Decision

1. **Workspace owners and admins read their workspace's log** in Settings → Workspace → Audit log
   and through `GET /api/v1/workspaces/{id}/audit-log`: newest first, 50 entries a page, with a
   keyset cursor (time and id) so pages never repeat or skip an entry while new ones arrive.
2. **The installation's administrator can add the installation's own entries** (servers, settings,
   upgrades), which belong to no workspace (`installation=true`). Nobody else sees them.
3. **Entries carry names as they are.** The reader joins the service, project, environment, server
   or workspace an entry touched, and the project it belongs to; soft-deleted rows keep their names,
   so a deleted service is still named. Without a row, the name the entry recorded is used (a domain's
   hostname, a token's name).
4. **Filters are by category and person.** A category is the first part of the actions (service,
   deployment, variables, domain…); the people are those who appear in the log.
5. **The dashboard words the entries**: a sentence per action where the rule would read badly
   ("changed the variables of api"), "verb noun name" otherwise, so a new action still reads. The
   recorded data folds out for each entry. It never holds secret values: variables record their
   names, credentials are never recorded.

## Consequences

- Entries are kept for as long as the installation runs; a retention setting can come when logs
  grow large enough to matter.
- Actions made before this release read the same way: nothing was migrated.
- Restricted API tokens cannot read the log, as they cannot read the workspace's members.
