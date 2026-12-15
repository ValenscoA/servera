#!/bin/sh
# Installs a function's package.json dependencies next to it (ADR 0067); the cache is the
# workspace's, shared by its functions' prepares and never seen by a running function.
set -eu
cd "${1:-/fn/app}"
if [ ! -f package.json ]; then echo "Nothing to install"; exit 0; fi
if [ -f package-lock.json ]; then cmd=ci; else cmd=install; fi
npm "$cmd" --omit=dev --no-audit --no-fund --cache /fn/cache/npm --loglevel=warn
echo "Installed package.json's dependencies"
