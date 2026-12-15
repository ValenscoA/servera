# Health checks

A service's health check decides when a new deployment takes traffic, and, with **Keep
checking** on, keeps watching it afterwards ([ADR 0052](../adr/0052-liveness-checks.md)). Set it
in the service's **Settings → Deploy → Healthcheck**.

## When a deployment is healthy

- **HTTP path:** the path (for example `/health`) answers with a 2xx or a redirect.
- **Command:** a one-line command run in the container exits 0, for example
  `pg_isready -q` or `curl -fsS localhost:3000/health`. It runs with `sh -c`, so the image needs a
  shell; it has 10 seconds.
- **Neither:** a service with a domain is healthy once its port accepts connections; one without
  traffic (a worker) once it has kept running for a few seconds.

The old deployment keeps serving until the new one is healthy. One that is not healthy within the
timeout (300 seconds by default) fails, and the old one stays.

## Keep checking

Once a deployment is live, nothing else notices a process that hangs or deadlocks while it keeps
running. With **Keep checking** on (it needs a path or a command), every replica is checked every
20 seconds. After 3 failures in a row:

| Restart policy | What happens |
|---|---|
| On failure, Always | The replica is restarted, up to the policy's maximum (10 by default); a replica that passes for 30 minutes is forgiven its earlier restarts. |
| Never | The replica is marked **unresponsive**: the deployment shows as crashed and the **Crashed** alert goes out. It is healthy again, with a **Recovered** alert, once it answers. |

A replica that is restarted counts in its restarts, and its deployment says why. Restarts that run
out leave it unresponsive, as with Never. Turning Keep checking on or off, or changing what it
checks, applies to the running replicas without restarting them.

Databases are not checked this way: a database with a standby is watched by automatic takeover
([high availability](high-availability.md)).

In `servera.ts`: `deploy: { healthcheckPath: "/health", liveness: true }` or
`deploy: { healthcheckCommand: "pg_isready -q", liveness: true }`.
