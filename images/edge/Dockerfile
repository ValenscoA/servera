# Servera's edge (ADR 0063): Caddy, as the official image ships it, built with the one module the
# edge needs beyond it: caddy-ratelimit, by Caddy's author, for rate limits per domain. Its version
# is pinned to a commit, verified against the Go checksum database when it is built.
#
# The image is versioned on its own (VERSION): <Caddy version>-<revision>. A Servera release
# publishes it only when VERSION changes, so an upgrade restarts the edge only when the edge itself
# changed. Any change here needs a new VERSION, here and in deploy/production's compose files.
#
#   docker build -t servera-edge images/edge
ARG CADDY_VERSION=2.11.9
FROM caddy:${CADDY_VERSION}-builder-alpine AS build
ARG RATELIMIT_VERSION=v0.1.1-0.20260612195517-5625512f24f6
RUN xcaddy build --with github.com/mholt/caddy-ratelimit@${RATELIMIT_VERSION}

FROM caddy:${CADDY_VERSION}-alpine
COPY --from=build /usr/bin/caddy /usr/bin/caddy
LABEL org.opencontainers.image.title="Servera edge" \
      org.opencontainers.image.description="Caddy with the rate limit module" \
      org.opencontainers.image.licenses="Apache-2.0" \
      dev.servera.edge.modules="rate_limit"
