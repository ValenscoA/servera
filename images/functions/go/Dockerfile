# The Go runtime for functions (ADR 0067). The tag is Go's minor version and our revision: VERSION.
# Prepare builds the function once; it then runs as a static binary.
ARG GO_VERSION=1.27
FROM golang:${GO_VERSION}-alpine
RUN adduser -D -H -u 1000 fn
COPY fn main.go.tmpl /opt/servera/
RUN chmod 0755 /opt/servera/fn
ENV SERVERA_FN_RUNTIME=go CGO_ENABLED=0 GOTOOLCHAIN=local GOFLAGS=-mod=mod
USER fn
WORKDIR /fn/app
ENTRYPOINT ["/opt/servera/fn"]
CMD ["serve"]
