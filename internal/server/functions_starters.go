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

const denoHTTP = `// A function answers HTTP requests with fetch(): a web-standard Request in, a Response out.
// Packages are imported with npm: or jsr: and downloaded when you deploy.
export default {
  fetch(req: Request): Response {
    const url = new URL(req.url);
    if (url.pathname === "/") {
      return Response.json({ hello: "world", at: new Date().toISOString() });
    }
    return new Response("Not found", { status: 404 });
  },
};
`

const denoWebhook = `// Receives a webhook: checks its signature with the WEBHOOK_SECRET variable, then handles it.
import { createHmac, timingSafeEqual } from "node:crypto";
import { Buffer } from "node:buffer";

export default {
  async fetch(req: Request): Promise<Response> {
    if (req.method !== "POST") return new Response("Method not allowed", { status: 405 });
    const body = await req.text();
    const secret = Deno.env.get("WEBHOOK_SECRET") ?? "";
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

const denoCron = `// Runs on the service's cron schedule: scheduled() once per tick, then the container exits.
export default {
  async scheduled() {
    const res = await fetch("https://api.github.com/zen");
    console.log("GitHub says:", await res.text());
  },
};
`

const goHTTP = `// A function answers HTTP requests with Handle; Servera writes main. Add packages to the imports
// (and a go.mod if you like): they are downloaded when you deploy.
package main

import (
	"encoding/json"
	"net/http"
	"time"
)

func Handle(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"hello": "world", "at": time.Now().UTC().Format(time.RFC3339)})
}
`

const goWebhook = `// Receives a webhook: checks its signature with the WEBHOOK_SECRET variable, then handles it.
package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
)

func Handle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	body, _ := io.ReadAll(r.Body)
	secret := os.Getenv("WEBHOOK_SECRET")
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	expected := hex.EncodeToString(mac.Sum(nil))
	given := strings.TrimPrefix(r.Header.Get("X-Signature"), "sha256=")
	if secret == "" || !hmac.Equal([]byte(given), []byte(expected)) {
		http.Error(w, "Bad signature", http.StatusUnauthorized)
		return
	}
	var event map[string]any
	_ = json.Unmarshal(body, &event)
	log.Println("received", event["type"])
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(` + "`" + `{"ok":true}` + "`" + `))
}
`

const goCron = `// Runs on the service's cron schedule: Scheduled once per tick, then the container exits.
package main

import (
	"fmt"
	"io"
	"net/http"
)

func Scheduled() {
	res, err := http.Get("https://api.github.com/zen")
	if err != nil {
		fmt.Println("GitHub did not answer:", err)
		return
	}
	defer res.Body.Close()
	zen, _ := io.ReadAll(res.Body)
	fmt.Println("GitHub says:", string(zen))
}
`

const phpHTTP = `<?php
// Every request runs index.php. Add a composer.json for packages; they are installed when you
// deploy, and vendor/autoload.php loads them.
header('Content-Type: application/json');
$path = parse_url($_SERVER['REQUEST_URI'], PHP_URL_PATH);
if ($path !== '/') {
    http_response_code(404);
    echo json_encode(['error' => 'not found']);
    return;
}
echo json_encode(['hello' => 'world', 'at' => gmdate('c')]);
`

const phpWebhook = `<?php
// Receives a webhook: checks its signature with the WEBHOOK_SECRET variable, then handles it.
if ($_SERVER['REQUEST_METHOD'] !== 'POST') {
    http_response_code(405);
    return;
}
$body = file_get_contents('php://input');
$secret = getenv('WEBHOOK_SECRET') ?: '';
$expected = hash_hmac('sha256', $body, $secret);
$given = preg_replace('/^sha256=/', '', $_SERVER['HTTP_X_SIGNATURE'] ?? '');
if ($secret === '' || !hash_equals($expected, $given)) {
    http_response_code(401);
    echo 'Bad signature';
    return;
}
$event = json_decode($body, true);
error_log('received ' . ($event['type'] ?? 'an event'));
header('Content-Type: application/json');
echo json_encode(['ok' => true]);
`

const phpCron = `<?php
// Runs on the service's cron schedule from the command line, once per tick (scheduled.php, when
// there is one, runs instead).
$context = stream_context_create(['http' => ['header' => "User-Agent: servera-function\r\n"]]);
$zen = @file_get_contents('https://api.github.com/zen', false, $context);
echo $zen === false ? "GitHub did not answer\n" : "GitHub says: $zen\n";
`
