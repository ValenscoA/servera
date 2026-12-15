# 0057. Environment sync

- **Status:** Accepted
- **Date:** 2026-12-15

## Context

Something tried in staging reached production by hand: the same settings and variables set again,
one by one, and whatever was forgotten broke production. A new environment could be copied from
another once, at creation, and never again. Railway syncs one environment's changes into another.

## Decision

1. **Compare, then copy what is chosen.** The comparison lists, for every service in both
   environments, each setting that differs with both values (the four sections a deploy applies,
   compared as change sets compare them, ADR 0056) and each variable by name: added (only in the
   source), changed (different values) or removed (only in the target). Shared variables the same way.
   Values are never returned.
2. **Copying writes the target's saved settings and variables; nothing is deployed.** The copies
   wait in the target like any edit, and go out through its review and deploy as a change set. Sync
   needs no deploy path of its own, and production is never changed by surprise.
3. **A suggestion, not a mirror.** New settings and new variables are chosen at first. A variable
   whose value differs is not (a test key and a live key differ on purpose), nor one only in the
   target (copying would delete it), nor the settings that usually differ between environments: the
   branch, replicas and resources. Everything can be ticked.
4. **Sealed values are never copied or compared** (ADR 0051). A sealed variable new in the source is
   listed so it is not forgotten, to be set in the target by hand; one in both is not compared, since
   saying whether two match would tell something of them.
5. **What is copied is checked against a fresh comparison** when the request arrives; the result is
   validated as a whole before it is saved. Standbys, domains and volumes are not part of it.

## Alternatives considered

- **Deploying the target as part of the sync.** Rejected: a sync to production would deploy it
  without the review every other change gets.
- **Copying whole sections or the whole configuration.** Simpler, but it would carry the branch and
  scale of one environment into another, which is rarely wanted.

## Consequences

- The environment picker has **Sync <environment> From…** when the project has another environment.
- The audit log records each sync with its source and what was chosen.
- Services added to the project exist in every environment, so there is no service to create; a
  service that runs nothing in the target gets its source and settings from the copy.
