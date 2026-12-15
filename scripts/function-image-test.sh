#!/usr/bin/env bash
# Tests a function runtime image (ADR 0067) the way the agent uses it: the files copied into a
# volume, prepared with the network, then served and run with no network, a read-only root file
# system and the volume read-only.
#
# Usage: scripts/function-image-test.sh <bun|node|python|deno|go|php> <image>
set -euo pipefail

RUNTIME=${1:?runtime}
IMAGE=${2:?image}
ID=fntest-$$
WORK=$(mktemp -d)
cleanup() {
  docker rm -f "$ID-serve" >/dev/null 2>&1 || true
  docker volume rm -f "$ID-app" "$ID-cache" >/dev/null 2>&1 || true
  rm -rf "$WORK"
}
trap cleanup EXIT
fail() { printf '\033[31m✖ %s\033[0m\n' "$*" >&2; exit 1; }
ok() { printf '\033[32m✔ %s\033[0m\n' "$*"; }

mkdir -p "$WORK/src/lib"
case "$RUNTIME" in
  bun)
    cat >"$WORK/src/index.ts" <<'EOF'
import { nanoid } from "nanoid@5.0.9";
import { greet } from "./lib/greet";
export default {
  async fetch(req: Request) {
    const body = req.method === "POST" ? await req.text() : "";
    return Response.json({ ok: nanoid().length === 21, hi: greet("x"), path: new URL(req.url).pathname, body });
  },
  scheduled() { console.log("scheduled ran"); },
};
EOF
    echo 'export const greet = (n: string) => `hello ${n}`;' >"$WORK/src/lib/greet.ts"
    PROBE=(bun -e 'const r = await fetch("http://127.0.0.1:3000/a", { method: "POST", body: "ping" }); console.log(r.status, await r.text())')
    ;;
  node)
    cat >"$WORK/src/index.ts" <<'EOF'
import dayjs from 'dayjs'
import { greet } from './lib/greet'
enum Kind { A = 'a' }
export default {
  async fetch(req: Request) {
    const body = req.method === 'POST' ? await req.text() : ''
    return Response.json({ ok: dayjs(0).year() === 1970 && Kind.A === 'a', hi: greet('x'), path: new URL(req.url).pathname, body })
  },
  scheduled() { console.log('scheduled ran') },
}
EOF
    echo 'export const greet = (n: string): string => `hello ${n}`' >"$WORK/src/lib/greet.ts"
    echo '{"type":"module","dependencies":{"dayjs":"1.11.13"}}' >"$WORK/src/package.json"
    PROBE=(node -e 'fetch("http://127.0.0.1:3000/a", { method: "POST", body: "ping" }).then(async (r) => console.log(r.status, await r.text()))')
    ;;
  deno)
    cat >"$WORK/src/main.ts" <<'EOF'
import { nanoid } from "npm:nanoid@5.0.9";
import { greet } from "./lib/greet.ts";
export default {
  async fetch(req: Request) {
    const body = req.method === "POST" ? await req.text() : "";
    return Response.json({ ok: nanoid().length === 21, hi: greet("x"), path: new URL(req.url).pathname, body });
  },
  scheduled() { console.log("scheduled ran"); },
};
EOF
    echo 'export const greet = (n: string) => `hello ${n}`;' >"$WORK/src/lib/greet.ts"
    PROBE=(deno eval 'const r = await fetch("http://127.0.0.1:3000/a", { method: "POST", body: "ping" }); console.log(r.status, await r.text())')
    ;;
  go)
    cat >"$WORK/src/main.go" <<'EOF'
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/google/uuid"
)

func Handle(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	json.NewEncoder(w).Encode(map[string]any{"ok": len(uuid.NewString()) == 36, "hi": greet("x"), "path": r.URL.Path, "body": string(body)})
}

func Scheduled() { fmt.Println("scheduled ran") }
EOF
    printf 'package main\n\nfunc greet(n string) string { return "hello " + n }\n' >"$WORK/src/greet.go"
    rmdir "$WORK/src/lib"
    # busybox wget prints no status: a failed request fails the command instead.
    PROBE=(sh -c 'printf "200 "; wget -qO- --post-data=ping http://127.0.0.1:3000/a')
    ;;
  php)
    cat >"$WORK/src/index.php" <<'EOF'
<?php
require __DIR__ . '/vendor/autoload.php';
require __DIR__ . '/lib/greet.php';
header('Content-Type: application/json');
echo json_encode(['ok' => strlen(Ramsey\Uuid\Uuid::uuid4()->toString()) === 36, 'hi' => greet('x'),
  'path' => parse_url($_SERVER['REQUEST_URI'], PHP_URL_PATH), 'body' => file_get_contents('php://input')], JSON_UNESCAPED_SLASHES);
EOF
    echo '<?php function greet(string $n): string { return "hello $n"; }' >"$WORK/src/lib/greet.php"
    echo '<?php echo "scheduled ran\n";' >"$WORK/src/scheduled.php"
    echo '{"require":{"ramsey/uuid":"^4.7"}}' >"$WORK/src/composer.json"
    PROBE=(php -r '$c = stream_context_create(["http" => ["method" => "POST", "header" => "Content-Type: text/plain", "content" => "ping"]]); $b = file_get_contents("http://127.0.0.1:3000/a", false, $c); echo explode(" ", $http_response_header[0])[1], " ", $b, "\n";')
    ;;
  python)
    cat >"$WORK/src/main.py" <<'EOF'
# /// script
# dependencies = ["humanize==4.12.3"]
# ///
import humanize
from lib.greet import greet

async def handler(request):
    body = (await request.body()).decode()
    return {"ok": humanize.naturalsize(1000000) == "1.0 MB", "hi": greet("x"), "path": request.url.path, "body": body}

def scheduled():
    print("scheduled ran")
EOF
    printf 'def greet(n):\n    return f"hello {n}"\n' >"$WORK/src/lib/greet.py"
    PROBE=(python -c 'import urllib.request as u; r = u.urlopen(u.Request("http://127.0.0.1:3000/a", data=b"ping", method="POST")); print(r.status, r.read().decode())')
    ;;
  *) fail "unknown runtime $RUNTIME" ;;
esac

docker volume create "$ID-app" >/dev/null
docker volume create "$ID-cache" >/dev/null
# The agent copies the files in through Docker's archive API; a copy from a bind mount is the same.
docker run --rm -v "$WORK/src:/src:ro" -v "$ID-app:/fn/app" --user 0 --entrypoint sh "$IMAGE" -c 'cp -r /src/. /fn/app/'

out=$(docker run --rm -v "$ID-app:/fn/app" -v "$ID-cache:/fn/cache" --user 0 "$IMAGE" prepare 2>&1) || fail "prepare: $out"
ok "prepare: $(echo "$out" | tail -1)"

run=(--network none -v "$ID-app:/fn/app:ro" --read-only --tmpfs /tmp)
docker run -d --name "$ID-serve" "${run[@]}" -e PORT=3000 "$IMAGE" serve >/dev/null
for _ in $(seq 1 30); do docker logs "$ID-serve" 2>&1 | grep 'Listening on 3000' >/dev/null && break; sleep 0.5; done
got=$(docker exec "$ID-serve" "${PROBE[@]}" 2>&1) || fail "serve: $got $(docker logs "$ID-serve" 2>&1 | tail -5)"
case "$got" in "200 "*) ;; *) fail "serve answered: $got" ;; esac
for want in '"ok":true' '"hello x"' '"/a"' '"ping"'; do
  case "$got" in *"$want"*) ;; *) fail "serve answered without $want: $got" ;; esac
done
ok "serve, offline and read-only: $got"

got=$(docker run --rm "${run[@]}" "$IMAGE" run 2>&1) || fail "run: $got"
[ "$got" = "scheduled ran" ] || fail "run printed: $got"
ok "run: scheduled() once, then exit 0"

ok "$RUNTIME image passed"
