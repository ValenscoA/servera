# Crawl4AI on Servera

A crawler that turns web pages into clean, LLM-ready Markdown and structured data, over an HTTP API and MCP.

- Category: AI
- License: Apache-2.0 (with attribution)
- Website: https://crawl4ai.com
- Template: https://github.com/servera-build/servera/tree/main/templates/crawl4ai
- Deployed and checked on a test server every night.

## What it creates

- Crawl4AI: on its own domain (`unclecode/crawl4ai:0.9`)

Generated for it: CRAWL4AI_API_TOKEN.

## The first sign-in

No sign-in page: every route but /health needs the generated CRAWL4AI_API_TOKEN as Authorization: Bearer &lt;token&gt;, its MCP server (/mcp/sse) included. The playground at /playground loads without it and takes it in its token bar. For extraction with an LLM, set LLM_API_KEY (or the provider's own key) and LLM_PROVIDER on the service. Deep crawls stay off until CRAWL4AI_ALLOW_DEEP_CRAWL=true.

## Start it

On a Servera installation: New Project → Template → Crawl4AI, or `servera add -t crawl4ai`.
