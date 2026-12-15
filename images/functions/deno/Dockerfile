# The Deno runtime for functions (ADR 0067). The tag is Deno's version and our revision: VERSION.
ARG DENO_VERSION=2.9.9
FROM denoland/deno:${DENO_VERSION}
COPY fn run.ts /opt/servera/
RUN chmod 0755 /opt/servera/fn
ENV SERVERA_FN_RUNTIME=deno DENO_NO_UPDATE_CHECK=1 DENO_NO_PROMPT=1
USER deno
WORKDIR /fn/app
ENTRYPOINT ["/opt/servera/fn"]
CMD ["serve"]
