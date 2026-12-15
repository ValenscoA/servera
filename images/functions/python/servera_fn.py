"""Serves or runs a function's main.py (ADR 0067).

serve: an ASGI app (FastAPI, Starlette) or a WSGI app (Flask) named `app` is served as it is; a
`handler(request)` function gets a Starlette Request and may return a Response, a dict or list
(JSON), a str (text), bytes, or None (204), sync or async.
run: `scheduled()` is called once, sync or async; without it, importing main.py was the run."""
import asyncio
import importlib
import inspect
import os
import sys


def as_asgi(app):
    # Flask and other WSGI apps take (environ, start_response); ASGI apps are async callables.
    call = app if inspect.isfunction(app) or inspect.ismethod(app) else getattr(app, "__call__", app)
    if inspect.iscoroutinefunction(call) or inspect.iscoroutinefunction(app):
        return app
    try:
        params = inspect.signature(call).parameters
    except (TypeError, ValueError):
        return app
    if len(params) == 2:
        from a2wsgi import WSGIMiddleware

        return WSGIMiddleware(app)
    return app


def from_handler(handler):
    from starlette.applications import Starlette
    from starlette.responses import JSONResponse, PlainTextResponse, Response
    from starlette.routing import Route

    async def endpoint(request):
        result = handler(request)
        if inspect.isawaitable(result):
            result = await result
        if isinstance(result, Response):
            return result
        if result is None:
            return Response(status_code=204)
        if isinstance(result, (dict, list)):
            return JSONResponse(result)
        if isinstance(result, bytes):
            return Response(result)
        return PlainTextResponse(str(result))

    methods = ["GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"]
    return Starlette(routes=[Route("/{path:path}", endpoint, methods=methods)])


def main():
    mode = sys.argv[1]
    module = importlib.import_module("main")
    if mode == "run":
        fn = getattr(module, "scheduled", None)
        if fn is not None:
            result = fn()
            if inspect.isawaitable(result):
                asyncio.run(result)
        return
    if hasattr(module, "app"):
        app = as_asgi(module.app)
    elif hasattr(module, "handler"):
        app = from_handler(module.handler)
    else:
        print("main.py has neither app nor handler(request) to serve", file=sys.stderr)
        sys.exit(64)
    import uvicorn

    port = int(os.environ.get("PORT", "8080"))
    print(f"Listening on {port}", flush=True)
    uvicorn.run(app, host="0.0.0.0", port=port, log_level="warning", proxy_headers=True, forwarded_allow_ips="*")


if __name__ == "__main__":
    main()
