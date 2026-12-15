# 0066. Sleeping previews

- **Status:** Accepted
- **Date:** 2026-12-15

## Context

Each open pull request runs every service of its project, mostly unvisited. On the servers people
run Servera on, memory is what runs out first: five previews of a project with an app and a worker
hold ten containers' memory all day. Railway sleeps idle services to save money; here it saves
memory.

## Decision

1. **A preview's app with a domain sleeps** once no request reached it for the project's while
   (Project → Settings → Previews → Sleep after; 30 minutes by default, or never). Each agent reports
   when its edge last served each service; the control plane takes the latest of every server and
   compares it with when the app went live or last woke.
2. **Sleeping is planned, not stopped.** The deployment stays live; the planner gives the service no
   containers and turns its domains into routes to the agent. Nothing else changes: its address,
   variables and volumes stay, and the deployment is not reported crashed, since no container of it
   is expected.
3. **A request wakes it.** The edge passes it, after the domain's rate limit and sign-in, to the
   agent, which only takes such requests from the edge. The agent asks the control plane to wake the
   service, waits until the edge serves it again and its containers on that server are healthy, and
   sends the client back to the same address (`307`, which keeps the method and body). After 90
   seconds the client gets a page that reloads. Wake Up in the dashboard and a new deployment wake it
   too.
4. **Only previews, only apps reached through a domain.** Databases keep their data warm; workers and
   cron jobs have no request to wake them, and a call over the private network does not.
5. Nothing sleeps while any server's agent cannot wake it (an older agent).

## Alternatives considered

- **Holding the request and proxying it once the app is up**: the agent would have to reach every
  environment's containers by name from wherever it runs; sending the client back reaches the app
  through the edge as any request does.
- **Sleeping every environment**: production should not pay a cold start; a project that wants it
  for staging can be offered that later.
- **Stopping the containers in place**: Docker keeps them, but the control plane would need a second
  notion of a deployment that exists without running; planning nothing for it reuses what agents
  already do.

## Consequences

- The first visit after a while takes as long as the app takes to start.
- A client that does not follow redirects sees `307` for the first request.
- Previews' databases keep running.
