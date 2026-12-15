# 0052. Liveness checks

- **Status:** Accepted
- **Date:** 2026-12-15

## Context

A service's health check ran only while a deployment started: it decided when traffic switched to
the new version. Afterwards a process that hung or deadlocked while it kept running was never
noticed: Docker restarts a container whose process exits, not one that stops answering. The health
check could also only ask an HTTP path, so a worker without one had no check at all. Railway added
continuous health checks (HTTP, TCP or a command) with restarts governed by the restart policy.

## Decision

1. **A health check is an HTTP path or a command.** The command is one line, run in the container
   with `sh -c`, and healthy when it exits 0 within 10 seconds. The two are exclusive. Without
   either, a service with traffic waits for its port, as before.
2. **Keep checking is opt-in per service** (`deploy.liveness`) and needs a path or a command: a
   bare port check would restart every worker that does not listen on its port. Turning it on for
   everyone would restart apps whose health endpoint is slow under load; the person who knows the
   endpoint decides.
3. **The node checks; the restart policy decides.** The agent checks each replica every 20 seconds
   once it is healthy. After 3 failures in a row it restarts the replica if the policy is on-failure
   or always and the replica's restarts by this check are under the policy's maximum (10 when
   unset); 30 minutes of passing forgives earlier restarts. With never, with the maximum reached,
   and for a database under automatic takeover (supervised, ADR 0032), it marks the replica
   **unresponsive** instead and keeps checking; a pass makes it healthy again.
4. **Unresponsive is a crash to the control plane.** The deployment is marked crashed with the
   check's error and the existing Crashed alert goes out; Recovered follows when it answers again.
   No new event type: subscribers to crashes are the ones who want to know.
5. **The settings are outside the workload's hash**, as the startup check's are: they reach the
   nodes with a deployment, like every deploy setting, and the agent applies a change to what it
   checks without recreating the container.

## Consequences

- A restart by the check is a restart of the same container: its filesystem stays, memory and
  `/dev/shm` do not. Restarts are reported with Docker's own.
- The interval, threshold and command timeout are fixed for now; a slow endpoint should be a cheap
  one (`/health` that does not touch the database), or the check a command.
- The check runs from the node: an HTTP check reaches the replica on its environment network, a
  command runs inside it.
