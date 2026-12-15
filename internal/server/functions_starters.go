package server

// A new function's first files (ADR 0067), per runtime: small, working, and showing where to go
// from there.

const bunHTTP = `// A function answers HTTP requests with fetch(): a web-standard Request in, a Response out.
// Packages are imported by name, optionally with a version, and installed when you deploy.
export default {
  async fetch(req: Request): Promise<Response> {
    const url = new URL(req.url);
    if (url.pathname === "/") {
      return Response.json({ hello: "world", at: new Date().toISOString() });
    }
    return new Response("Not found", { status: 404 });
  },
};
`

const bunWebhook = `// Receives a webhook: checks its signature with the WEBHOOK_SECRET variable, then handles it.
import { createHmac, timingSafeEqual } from "node:crypto";

export default {
  async fetch(req: Request): Promise<Response> {
    if (req.method !== "POST") return new Response("Method not allowed", { status: 405 });
    const body = await req.text();
    const secret = process.env.WEBHOOK_SECRET ?? "";
    const expected = createHmac("sha256", secret).update(body).digest("hex");
    const given = (req.headers.get("x-signature") ?? "").replace(/^sha256=/, "");
    if (!secret || given.length !== expected.length || !timingSafeEqual(Buffer.from(given), Buffer.from(expected))) {
      return new Response("Bad signature", { status: 401 });
    }
    const event = JSON.parse(body);
    console.log("received", event.type ?? "an event");
    return Response.json({ ok: true });
  },
};
`

const bunCron = `// Runs on the service's cron schedule: scheduled() once per tick, then the container exits.
export default {
  async scheduled() {
    const res = await fetch("https://api.github.com/zen");
    console.log("GitHub says:", await res.text());
  },
};
`

const nodeHTTP = `// A function answers HTTP requests with fetch(): a web-standard Request in, a Response out.
// Add a package.json for packages; they are installed when you deploy.
export default {
  async fetch(req: Request): Promise<Response> {
    const url = new URL(req.url)
    if (url.pathname === '/') {
      return Response.json({ hello: 'world', at: new Date().toISOString() })
    }
    return new Response('Not found', { status: 404 })
  },
}
`

const nodeWebhook = `// Receives a webhook: checks its signature with the WEBHOOK_SECRET variable, then handles it.
import { createHmac, timingSafeEqual } from 'node:crypto'

export default {
  async fetch(req: Request): Promise<Response> {
    if (req.method !== 'POST') return new Response('Method not allowed', { status: 405 })
    const body = await req.text()
    const secret = process.env.WEBHOOK_SECRET ?? ''
    const expected = createHmac('sha256', secret).update(body).digest('hex')
    const given = (req.headers.get('x-signature') ?? '').replace(/^sha256=/, '')
    if (!secret || given.length !== expected.length || !timingSafeEqual(Buffer.from(given), Buffer.from(expected))) {
      return new Response('Bad signature', { status: 401 })
    }
    const event = JSON.parse(body)
    console.log('received', event.type ?? 'an event')
    return Response.json({ ok: true })
  },
}
`

const nodeCron = `// Runs on the service's cron schedule: scheduled() once per tick, then the container exits.
export default {
  async scheduled() {
    const res = await fetch('https://api.github.com/zen')
    console.log('GitHub says:', await res.text())
  },
}
`

const pyHTTP = `# A function answers HTTP requests with handler(request): a Starlette Request in; return a dict
# (JSON), a str, or a Response. Or define an ASGI or WSGI app named app (FastAPI, Flask).
# Packages go in requirements.txt or in a "# /// script" block; they are installed when you deploy.
from datetime import datetime, timezone


def handler(request):
    if request.url.path == "/":
        return {"hello": "world", "at": datetime.now(timezone.utc).isoformat()}
    from starlette.responses import PlainTextResponse

    return PlainTextResponse("Not found", status_code=404)
`

const pyWebhook = `# Receives a webhook: checks its signature with the WEBHOOK_SECRET variable, then handles it.
import hashlib
import hmac
import json
import os

from starlette.responses import JSONResponse, PlainTextResponse


async def handler(request):
    if request.method != "POST":
        return PlainTextResponse("Method not allowed", status_code=405)
    body = await request.body()
    secret = os.environ.get("WEBHOOK_SECRET", "").encode()
    expected = hmac.new(secret, body, hashlib.sha256).hexdigest()
    given = request.headers.get("x-signature", "").removeprefix("sha256=")
    if not secret or not hmac.compare_digest(given, expected):
        return PlainTextResponse("Bad signature", status_code=401)
    event = json.loads(body)
    print("received", event.get("type", "an event"))
    return JSONResponse({"ok": True})
`

const pyCron = `# Runs on the service's cron schedule: scheduled() once per tick, then the container exits.
import urllib.request


def scheduled():
    with urllib.request.urlopen("https://api.github.com/zen") as res:
        print("GitHub says:", res.read().decode())
`
