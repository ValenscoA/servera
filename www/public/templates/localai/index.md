# LocalAI on Servera

An OpenAI-compatible API that runs open models for text, images, audio and embeddings on your server's CPU.

- Category: AI
- License: MIT
- Website: https://localai.io
- Template: https://github.com/servera-build/servera/tree/main/templates/localai
- Deployed and checked on a test server every night.

## What it creates

- LocalAI: on its own domain (`localai/localai:v5.2.0`)

Generated for it: LOCALAI_API_KEY.

## The first sign-in

The web UI asks for the generated LOCALAI_API_KEY; API clients send it as Authorization: Bearer &lt;key&gt;, as to OpenAI. It starts with no model: install one with Browse Model Gallery, which also fetches its backend. Models run on the CPU, so the server's memory must hold the model: about 8 GB for a 7B model at Q4, less for the 1–4B models that suit most servers.

## Start it

On a Servera installation: New Project → Template → LocalAI, or `servera add -t localai`.
