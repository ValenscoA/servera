# The Node runtime for functions (ADR 0067). The tag is Node's major version and our revision:
# VERSION. tsx runs TypeScript as written, extensionless imports included.
ARG NODE_VERSION=24
FROM node:${NODE_VERSION}-slim
ARG TSX_VERSION=4.23.16
RUN mkdir -p /opt/servera && cd /opt/servera && npm init -y >/dev/null \
 && npm install --no-audit --no-fund "tsx@${TSX_VERSION}" >/dev/null && npm cache clean --force >/dev/null
COPY fn adapter.mjs prepare.sh /opt/servera/
RUN chmod 0755 /opt/servera/fn /opt/servera/prepare.sh
ENV SERVERA_FN_RUNTIME=node NODE_ENV=production
USER node
WORKDIR /fn/app
ENTRYPOINT ["/opt/servera/fn"]
CMD ["serve"]
