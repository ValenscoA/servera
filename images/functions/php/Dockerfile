# The PHP runtime for functions (ADR 0067), on FrankenPHP. The tag is PHP's minor version and our
# revision: VERSION.
ARG FRANKENPHP_VERSION=1.14.1
ARG PHP_VERSION=8.4
FROM composer:2.11.3 AS composer
FROM dunglas/frankenphp:${FRANKENPHP_VERSION}-php${PHP_VERSION}-alpine
COPY --from=composer /usr/bin/composer /usr/bin/composer
RUN adduser -D -H -u 1000 fn
COPY fn Caddyfile /opt/servera/
RUN chmod 0755 /opt/servera/fn
# Caddy keeps its state under XDG dirs: the writable /tmp, the root file system being read-only.
ENV SERVERA_FN_RUNTIME=php XDG_DATA_HOME=/tmp/caddy-data XDG_CONFIG_HOME=/tmp/caddy-config
USER fn
WORKDIR /fn/app
ENTRYPOINT ["/opt/servera/fn"]
CMD ["serve"]
