#!/usr/bin/env bash
# Tests scripts/upgrade.sh against the local dev stack:
#   1. a good upgrade (same code, new image tags): healthy, data kept
#   2. a bad upgrade: the "new version" deletes data and crashes; the upgrade must roll back,
#      restore the database from its pre-upgrade backup and run the previous images again
#   3. finding the newest release (--check): a release candidate is offered the newest release,
#      candidates included, and a final release the newest final one
#
# Usage: scripts/upgrade-test.sh
set -euo pipefail

URL=${SERVERA_URL:-http://servera.localhost}
EMAIL=${SERVERA_EMAIL:-admin@example.com}
PASSWORD=${SERVERA_PASSWORD:-correct-horse-battery}
ROOT=$(cd "$(dirname "$0")/.." && pwd)
DEV="$ROOT/deploy/dev"
BACKUPS=$(mktemp -d)
JAR=$(mktemp)

ok() { printf '\033[32m✔ %s\033[0m\n' "$*"; }
fail() { printf '\033[31m✖ %s\033[0m\n' "$*"; exit 1; }
step() { printf '\n\033[1;36m▸ %s\033[0m\n' "$*"; }
api() { curl -sS --fail-with-body -b "$JAR" -c "$JAR" -X "$1" "$URL/api/v1$2" -H "Content-Type: application/json" -H "Origin: $URL" ${3:+-d "$3"}; }
login() {
  for _ in $(seq 1 30); do api POST /auth/login "{\"email\":\"$EMAIL\",\"password\":\"$PASSWORD\"}" >/dev/null 2>&1 && return; sleep 2; done
  fail "cannot log in"
}
marker_exists() { docker exec servera-db psql -U servera -d servera -tAc "SELECT count(*) FROM projects WHERE name='upgrade-marker' AND deleted_at IS NULL"; }
upgrade() { "$ROOT/scripts/upgrade.sh" --dir "$DEV" --compose-file "$DEV/compose.yaml" --env-file "$DEV/.env" --backup-dir "$BACKUPS" --no-pull --keep-stack "$@"; }

cleanup() {
  # Back to the normal dev images.
  sed -i.bak '/^SERVERA_SERVER_IMAGE=/d; /^SERVERA_AGENT_IMAGE=/d' "$DEV/.env" && rm -f "$DEV/.env.bak"
  docker compose -f "$DEV/compose.yaml" --env-file "$DEV/.env" up -d servera-server servera-agent >/dev/null 2>&1 || true
  docker rmi servera/server:upgrade-good servera/agent:upgrade-good servera/server:upgrade-bad >/dev/null 2>&1 || true
  rm -f "$JAR"
}
trap cleanup EXIT

login
api POST /projects '{"name":"upgrade-marker"}' >/dev/null
[ "$(marker_exists)" = 1 ] && ok "marker project created" || fail "marker project created"

step "Good upgrade"
# A different image (new ID) with the same code, like a new release.
for t in server agent; do
  printf 'FROM servera/%s:dev\nLABEL dev.servera.test=upgrade-good\n' "$t" | docker build -q -t "servera/$t:upgrade-good" - >/dev/null
done
upgrade --server-image servera/server:upgrade-good --agent-image servera/agent:upgrade-good
[ "$(docker inspect -f '{{.Config.Image}}' servera-server)" = servera/server:upgrade-good ] && ok "running the new image" || fail "running the new image"
[ "$(marker_exists)" = 1 ] && ok "data kept" || fail "data kept"
if ls "$BACKUPS"/*-before-upgrade.dump >/dev/null 2>&1; then ok "pre-upgrade backup written"; else fail "no pre-upgrade backup"; fi

step "Same version again (no-op)"
OUT=$(upgrade --server-image servera/server:upgrade-good --agent-image servera/agent:upgrade-good 2>&1)
echo "$OUT" | grep -c "nothing to upgrade" >/dev/null && ok "re-running with the same images changes nothing" || { echo "$OUT"; fail "same-version upgrade did not short-circuit"; }

step "Bad upgrade (deletes data, then crashes)"
docker build -q -t servera/server:upgrade-bad - >/dev/null <<'DOCKERFILE'
FROM postgres:18-alpine
ENTRYPOINT ["sh", "-c", "psql \"$SERVERA_DATABASE_URL\" -c \"UPDATE projects SET deleted_at = now() WHERE name = 'upgrade-marker'\"; sleep 3; exit 1"]
DOCKERFILE
set +e
OUT=$(upgrade --server-image servera/server:upgrade-bad --agent-image servera/agent:upgrade-good --timeout 40 2>&1)
RC=$?
set -e
echo "$OUT" | tail -5
[ $RC -ne 0 ] && ok "upgrade reported failure" || fail "a broken upgrade reported success"
echo "$OUT" | grep -c "rolled back" >/dev/null && ok "rolled back" || fail "no rollback: $OUT"
[ "$(docker inspect -f '{{.Config.Image}}' servera-server)" = servera/server:upgrade-good ] && ok "previous image is running again" || fail "previous image is running again"
curl -sf "$URL/healthz" >/dev/null && ok "control plane healthy" || fail "control plane healthy"
[ "$(marker_exists)" = 1 ] && ok "database restored: the data the bad version deleted is back" || fail "data not restored"

step "Finding the newest release"
# --check with a release feed of our own, newest first, as GitHub lists them; only reads files.
CHK=$(mktemp -d)
cat >"$CHK/feed.json" <<'JSON'
[{"tag_name":"v0.2.0-rc.1","draft":false,"prerelease":true},
 {"tag_name":"v0.1.1","draft":false,"prerelease":false},
 {"tag_name":"v0.1.0","draft":false,"prerelease":false}]
JSON
: >"$CHK/compose.yaml"
newest_for() { # installed version
  printf 'FROM servera/agent:dev\nLABEL org.opencontainers.image.version=%s\n' "$1" |
    docker build -q -t servera/agent:upgrade-check - >/dev/null
  printf 'SERVERA_AGENT_IMAGE=servera/agent:upgrade-check\nSERVERA_RELEASES_URL="file://%s/feed.json"\n' "$CHK" >"$CHK/.env"
  "$ROOT/scripts/upgrade.sh" --dir "$CHK" --no-pull --check | sed -n 's/^Newest: *//p'
}
[ "$(newest_for v0.1.0-rc.9)" = v0.2.0-rc.1 ] && ok "a release candidate is offered the newest candidate" || fail "rc: $(newest_for v0.1.0-rc.9)"
[ "$(newest_for v0.1.0)" = v0.1.1 ] && ok "a final release is offered the newest final one" || fail "final: $(newest_for v0.1.0)"
docker rmi servera/agent:upgrade-check >/dev/null 2>&1 || true
rm -rf "$CHK"

step "Clean up"
login
PID=$(docker exec servera-db psql -U servera -d servera -tAc "SELECT id FROM projects WHERE name='upgrade-marker' AND deleted_at IS NULL LIMIT 1")
api DELETE "/projects/$PID" '{"confirmName":"upgrade-marker"}' >/dev/null && ok "marker project deleted" || fail "marker project deleted"
printf '\n\033[1;32mUpgrade test passed.\033[0m\n'
