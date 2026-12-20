# Qdrant on Servera

Vector database and similarity search for embeddings, with a REST API and a web dashboard.

- Category: AI
- License: Apache-2.0
- Website: https://qdrant.tech
- Template: https://github.com/servera-build/servera/tree/main/templates/qdrant
- Deployed and checked on a test server every night.

## What it creates

- Qdrant: on its own domain (`qdrant/qdrant:v1`)

Generated for it: QDRANT__SERVICE__API_KEY.

## The first sign-in

Every request needs the generated QDRANT__SERVICE__API_KEY, in the api-key header or as a bearer token; without it Qdrant lets anyone read and delete every collection. The dashboard at /dashboard asks for the same key. Only the REST API is published, not gRPC (6334). The key is read at each start: change the variable and redeploy. The health endpoints and /, which shows only the version, stay open.

## Start it

On a Servera installation: New Project → Template → Qdrant, or `servera add -t qdrant`.
