# Dify on Servera

Build LLM apps, agents, workflows and RAG pipelines on the models you choose, on Postgres with pgvector; files live in a bucket on the control plane's disk.

- Category: AI
- License: Dify Open Source License
- Website: https://dify.ai
- Template: https://github.com/servera-build/servera/tree/main/templates/dify
- Deployed and checked on a test server every night.

## What it creates

- Dify: on its own domain (`nginx:1.30`)
- API: private (`langgenius/dify-api:1.21.0`)
- Worker: private (`langgenius/dify-api:1.21.0`)
- Scheduler: private (`langgenius/dify-api:1.21.0`)
- Web: private (`langgenius/dify-web:1.21.0`)
- Code sandbox: private (`langgenius/dify-sandbox:0.2.15`)
- Plugins: private (`langgenius/dify-plugin-daemon:0.6.17-local`)
- Agent: private (`langgenius/dify-agent-backend:1.21.0`)
- SSRF proxy: private (`ubuntu/squid:6.6-24.04_beta`)
- Files: bucket (`pgsty/silo:RELEASE.2026-12-16T00-00-00Z`)
- Postgres: private (`pgvector/pgvector:pg18`)
- Redis: managed database (`valkey/valkey:9`)

Generated for it: DIFY_ADMIN_PASSWORD, DIFY_AGENT_API_TOKEN, MINIO_ROOT_PASSWORD, PLUGIN_DAEMON_KEY, PLUGIN_DIFY_INNER_API_KEY, POSTGRES_PASSWORD, REDIS_PASSWORD, SANDBOX_API_KEY, SECRET_KEY.

## The first sign-in

admin@example.com (DIFY_ADMIN_EMAIL) with DIFY_ADMIN_PASSWORD. Dify's install page makes its first visitor the admin, so the API installs Dify itself before it serves (the first start migrates for a minute or two) and the page is never open; it does so on the first deploy only, so change the email and password in Dify afterwards, not in the variables. Then add a model provider under Settings → Model Provider, which installs its plugin from Dify's marketplace. Agent apps run without a shell. Code nodes run in Dify's sandbox, whose web requests go through the SSRF proxy; on Servera it shares the project's private network with the other services, so give editing rights only to people you trust with code. For full URLs on webhook triggers and plugin endpoints, set TRIGGER_URL (https://&lt;domain&gt;) and ENDPOINT_URL_TEMPLATE (https://&lt;domain&gt;/e/{hook_id}) on API and Worker. Creating it needs object storage on the installation.

## Start it

On a Servera installation: New Project → Template → Dify, or `servera add -t dify`.
