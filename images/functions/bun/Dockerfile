# The Bun runtime for functions (ADR 0067). The tag is Bun's version and our revision: VERSION.
ARG BUN_VERSION=1.3.14
FROM oven/bun:${BUN_VERSION}-slim
COPY fn prepare.ts run.ts /opt/servera/
RUN chmod 0755 /opt/servera/fn
ENV SERVERA_FN_RUNTIME=bun NODE_ENV=production
# Containers run read-only with the prepared function at /fn/app; nothing here writes elsewhere.
USER bun
WORKDIR /fn/app
ENTRYPOINT ["/opt/servera/fn"]
CMD ["serve"]
