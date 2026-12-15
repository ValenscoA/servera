# The Python runtime for functions (ADR 0067). The tag is Python's minor version and our revision:
# VERSION. uv installs a function's packages; uvicorn and Starlette serve it.
ARG PYTHON_VERSION=3.13
FROM ghcr.io/astral-sh/uv:0.13.15 AS uv
FROM python:${PYTHON_VERSION}-slim
COPY --from=uv /uv /usr/local/bin/uv
ARG UVICORN_VERSION=0.57.0 STARLETTE_VERSION=1.10.0 A2WSGI_VERSION=1.10.11
RUN uv pip install --no-cache --target /opt/servera/py \
      "uvicorn==${UVICORN_VERSION}" "starlette==${STARLETTE_VERSION}" "a2wsgi==${A2WSGI_VERSION}" \
 && useradd --uid 1000 --no-create-home --shell /usr/sbin/nologin fn
COPY fn servera_fn.py prepare.py /opt/servera/
RUN chmod 0755 /opt/servera/fn
ENV SERVERA_FN_RUNTIME=python PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1
USER fn
WORKDIR /fn/app
ENTRYPOINT ["/opt/servera/fn"]
CMD ["serve"]
