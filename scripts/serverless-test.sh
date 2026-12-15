#!/usr/bin/env bash
# Serverless functions (ADR 0067, phase 2), end to end on the dev stack:
#
#   1. a new HTTP function scales to zero, gets a domain, and answers through its gateway
#   2. an idle instance is paused, then stopped, and comes back for the next request, fast
#   3. its private name wakes it too
#   4. a burst from zero starts instances one at a time up to the maximum; every request answers
#   5. a request that outlives the timeout gets 504
#   6. a function that crashes on a cold start answers 502 at once, without its output, and the
#      dashboard is told why
#   7. restarting the agent loses no request of a steady client
#
# Needs the dev stack (make dev) with the function runtimes built (scripts/dev-node.sh is not used).
set -euo pipefail

URL=${SERVERA_URL:-http://servera.localhost}
EMAIL=${SERVERA_EMAIL:-admin@example.com}
PASSWORD=${SERVERA_PASSWORD:-correct-horse-battery}
JAR=$(mktemp)
WORK=$(mktemp -d)
CREATED=() # "id|name"
cleanup() {
  if [ "${SERVERA_KEEP_TEST_PROJECTS:-0}" != 1 ]; then
    local p
    for p in "${CREATED[@]:-}"; do
      [ -n "$p" ] || continue
      curl -sS -o /dev/null -b "$JAR" -X DELETE "$URL/api/v1/projects/${p%%|*}" -H "Content-Type: application/json" \
        -H "Origin: $URL" -d "{\"confirmName\":\"${p#*|}\",\"skipFinalBackup\":true}" || true
    done
  fi
  rm -rf "$JAR" "$WORK"
}
trap cleanup EXIT

api() {
  local method=$1 path=$2 body=${3:-}
  curl -sS --fail-with-body -b "$JAR" -c "$JAR" -X "$method" "$URL/api/v1$path" \
    -H "Content-Type: application/json" -H "Origin: $URL" ${body:+-d "$body"}
}
json() { python3 -c "import sys,json; d=json.load(sys.stdin); print($1)"; }
step() { printf '\n\033[1;36m▸ %s\033[0m\n' "$*"; }
ok() { printf '\033[32m✔ %s\033[0m\n' "$*"; }
fail() { printf '\033[31m✖ %s\033[0m\n' "$*"; exit 1; }
latest() { api GET "/services/$1/deployments?environment=$2&limit=1"; }
wait_active() {
  local status=""
  for _ in $(seq 1 90); do
    status=$(latest "$1" "$2" | json 'd[0]["status"] if d else "none"')
    case $status in
      active) return 0 ;;
      failed|crashed|cancelled) fail "deployment $status: $(latest "$1" "$2" | json 'd[0]["statusDetail"]')" ;;
    esac
    sleep 1
  done
  fail "deployment did not become active ($status)"
}
state() { docker ps -a --filter "name=srv-$1-" --format '{{.State}}' | sort | uniq -c | tr -s ' ' | tr '\n' ' '; }
put_code() { # service code
  CODE=$2 python3 -c 'import json,os; print(json.dumps({"files":[{"path":"index.ts","content":os.environ["CODE"]}]}))' >"$WORK/code.json"
  api PUT "/services/$1/code?environment=$E" "$(cat "$WORK/code.json")" >/dev/null
}
set_scale() { # service json
  api GET "/services/$1/config?environment=$E" | SCALE=$2 python3 -c '
import json,os,sys
c=json.load(sys.stdin); c["deploy"]["scale"]=json.loads(os.environ["SCALE"]); print(json.dumps(c))' >"$WORK/cfg.json"
  api PUT "/services/$1/config?environment=$E" "$(cat "$WORK/cfg.json")" >/dev/null
}
deploy() { api POST "/services/$1/deployments?environment=$E" '{}' >/dev/null; sleep 1; wait_active "$1" "$E"; }
timed() { curl -s -o /dev/null -m 70 -w "%{http_code} %{time_total}" "$@"; }

api POST /auth/login "{\"email\":\"$EMAIL\",\"password\":\"$PASSWORD\"}" >/dev/null || fail "cannot sign in to $URL"
NAME="serverless-$(date +%s)"
read -r P E < <(api POST /projects "{\"name\":\"$NAME\"}" | json 'd["project"]["id"]+" "+d["environment"]["id"]')
CREATED+=("$P|$NAME")

step "1. A new HTTP function scales to zero, gets a domain, answers through its gateway"
S=$(api POST "/projects/$P/services" '{"name":"sl","source":{"type":"code","runtime":"bun"},"deploy":true}' | json 'd["id"]')
SLUG=$(api GET "/services/$S" | json 'd["slug"]')
wait_active "$S" "$E"
[ "$(api GET "/services/$S/config?environment=$E" | json 'd["deploy"].get("scale") is not None')" = True ] || fail "a new function is not serverless"
H=""
for _ in $(seq 1 20); do
  H=$(api GET "/services/$S/domains?environment=$E" | json 'd[0]["hostname"] if d else ""')
  [ -n "$H" ] && break
  sleep 1
done
[ -n "$H" ] || fail "the function got no domain"
put_code "$S" 'export default { async fetch(req: Request) { const ms = Number(new URL(req.url).searchParams.get("sleep") ?? 0); await Bun.sleep(ms); return Response.json({ ok: true }); } };'
set_scale "$S" '{"minInstances":0,"maxInstances":3,"concurrency":2,"pauseAfterSeconds":3,"stopAfterSeconds":15,"timeoutSeconds":2}'
deploy "$S"
sleep 2
r=$(timed "http://$H/")
[ "${r%% *}" = 200 ] || fail "the function answers $r"
# The agent reports its gateways every few seconds.
for _ in $(seq 1 15); do
  requests=$(api GET "/services/$S/function-activity?environment=$E" | json 'd["requests"]')
  [ "$requests" -ge 1 ] && break
  sleep 1
done
[ "$requests" -ge 1 ] || fail "the request did not pass the gateway"
ok "domain $H, answered through the gateway ($r s)"

step "2. Paused, then stopped, and back"
for _ in $(seq 1 120); do [ "$(state "$SLUG")" = " 1 paused " ] && break; sleep 0.5; done
[ "$(state "$SLUG")" = " 1 paused " ] || fail "not paused: $(state "$SLUG")"
r=$(timed "http://$H/")
[ "${r%% *}" = 200 ] || fail "from paused: $r"
awk -v t="${r#* }" 'BEGIN { exit !(t < 0.1) }' || fail "from paused took ${r#* } s"
ok "from paused: ${r#* } s"
for _ in $(seq 1 60); do [ -z "$(state "$SLUG")" ] && break; sleep 1; done
[ -z "$(state "$SLUG")" ] || fail "not stopped: $(state "$SLUG")"
r=$(timed "http://$H/")
[ "${r%% *}" = 200 ] || fail "from stopped: $r"
awk -v t="${r#* }" 'BEGIN { exit !(t < 1) }' || fail "from stopped took ${r#* } s"
ok "from stopped: ${r#* } s"

step "3. Its private name wakes it"
# The caller is a function too, kept running: functions run on this server, where it can be reached.
CALLER=$(api POST "/projects/$P/services" '{"name":"caller","source":{"type":"code","runtime":"bun"},"deploy":false}' | json 'd["id"]')
set_scale "$CALLER" '{"minInstances":1}'
deploy "$CALLER"
for _ in $(seq 1 60); do [ -z "$(state "$SLUG")" ] && break; sleep 1; done
CSLUG=$(api GET "/services/$CALLER" | json 'd["slug"]')
C=$(docker ps --filter "name=srv-$CSLUG-" --format '{{.Names}}' | head -1)
[ -n "$C" ] || fail "the caller does not run here"
got=$(docker exec "$C" bun -e "const t = Date.now(); const r = await fetch('http://$SLUG:8080/'); console.log(r.status, (Date.now() - t) / 1000)")
[ "${got%% *}" = 200 ] || fail "by its private name: $got"
ok "a stopped function answered its private name in ${got#* } s"

step "4. A burst from zero: one start at a time, up to the maximum"
for _ in $(seq 1 60); do [ -z "$(state "$SLUG")" ] && break; sleep 1; done
seq 1 60 | xargs -P 60 -I{} curl -s -o /dev/null -m 30 -w "%{http_code}\n" "http://$H/?sleep=300" | sort | uniq -c >"$WORK/burst"
[ "$(awk '$2 == 200 { print $1 }' "$WORK/burst")" = 60 ] || fail "burst: $(cat "$WORK/burst")"
running=$(docker ps --filter "name=srv-$SLUG-" -q | wc -l | tr -d ' ')
[ "$running" = 3 ] || fail "$running instances ran for the burst, not 3"
ok "60 of 60 answered with 3 instances"

step "5. A request longer than the timeout"
r=$(timed "http://$H/?sleep=3000")
[ "${r%% *}" = 504 ] || fail "a 3 s request with a 2 s timeout: $r"
ok "504 after ${r#* } s"

step "6. A function that crashes on a cold start"
until=$(($(date +%s) + 25))
put_code "$S" "if (Date.now() / 1000 > $until) throw new Error('boom at start'); export default { fetch() { return new Response('ok') } };"
deploy "$S"
for _ in $(seq 1 90); do [ -z "$(state "$SLUG")" ] && [ "$(date +%s)" -gt "$until" ] && break; sleep 1; done
body=$(curl -s -m 70 -w " %{http_code} %{time_total}" "http://$H/")
case "$body" in *"could not start."*" 502 "*) ;; *) fail "a crashing start answered: $body" ;; esac
case "$body" in *boom*) fail "the crash's output reached the visitor" ;; esac
awk -v t="${body##* }" 'BEGIN { exit !(t < 5) }' || fail "the crash took ${body##* } s to report"
for _ in $(seq 1 10); do
  why=$(api GET "/services/$S/function-activity?environment=$E" | json 'd.get("lastError","")')
  [ -n "$why" ] && break
  sleep 1
done
case "$why" in *boom*) ;; *) fail "the dashboard was not told why: $why" ;; esac
ok "502 in ${body##* } s; the dashboard says: ${why:0:60}…"

step "7. Restarting the agent under a steady client"
put_code "$S" 'export default { async fetch() { await Bun.sleep(50); return new Response("ok") } };'
set_scale "$S" '{"minInstances":1}'
deploy "$S"
(
  end=$(($(date +%s) + 30))
  while [ "$(date +%s)" -lt "$end" ]; do curl -s -o /dev/null -m 10 -w "%{http_code}\n" "http://$H/"; sleep 0.1; done
) >"$WORK/steady" &
sleep 6
docker restart servera-agent >/dev/null
wait
bad=$(grep -vc '^200$' "$WORK/steady" || true)
[ "$bad" = 0 ] || fail "$bad of $(wc -l <"$WORK/steady") requests failed across the restart: $(sort "$WORK/steady" | uniq -c | tr '\n' ' ')"
ok "$(wc -l <"$WORK/steady" | tr -d ' ') requests, none failed"

printf '\n\033[32mServerless functions passed.\033[0m\n'
