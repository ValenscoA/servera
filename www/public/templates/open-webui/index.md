# Open WebUI on Servera

Chat with AI models that Ollama runs on your server's CPU, where small models suit best.

- Category: AI
- License: Open WebUI License
- Website: https://openwebui.com
- Template: https://github.com/servera-build/servera/tree/main/templates/open-webui
- Deployed and checked on a test server every night.

## What it creates

- Open WebUI: on its own domain (`ghcr.io/open-webui/open-webui:v0.14.0`)
- Ollama: private (`ollama/ollama:0.40.22`)

Generated for it: WEBUI_ADMIN_PASSWORD, WEBUI_SECRET_KEY.

## The first sign-in

admin@localhost with WEBUI_ADMIN_PASSWORD; sign-up stays closed. Pull a model in Admin Panel → Settings → Models. Ollama runs models on the CPU, so small ones suit it.

## Start it

On a Servera installation: New Project → Template → Open WebUI, or `servera add -t open-webui`.
