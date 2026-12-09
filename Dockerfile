# Builder — digest-pinned (audit M9; CODING-STANDARDS §7: no floating tags).
# The tag names the Go release, so Dependabot proposes every Go release as a
# version change; a closed PR would silence later digests of a tag that
# stays the same (F-032). Tag and digest move together.
FROM --platform=$BUILDPLATFORM golang:1.27.5-bookworm@sha256:d4287285014a0f2664e06158c254c19ac707abbdc2120e66cf6a5b6b6d29ed8f AS builder

WORKDIR /app
COPY go.mod go.sum ./
# The image must carry exactly the Go release named by go.mod's toolchain
# line, the release CI tests and govulncheck scans. The image sets
# GOTOOLCHAIN=local, so one with another release would otherwise build
# silently with its own (F-036). Queried outside the module, so the answer
# is the image's own release.
RUN have="$(cd / && GOTOOLCHAIN=local go env GOVERSION)" \
    && want="$(awk '$1 == "toolchain" { print $2 }' go.mod)" \
    && if [ "$have" != "$want" ]; then \
         echo "builder image carries $have, go.mod's toolchain line names ${want:-none}:" \
              "move the builder's tag and digest, go.mod and mise.toml together" >&2; \
         exit 1; \
       fi
RUN go mod download
COPY ./ /app

ARG TARGETARCH
ARG TARGETOS
# VERSION is injected by the release workflow (git tag); local builds are "dev".
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath \
    -ldflags "-w -s -X github.com/xnyzer/mcp-oauth-gateway/pkg/version.Version=${VERSION}" \
    -o /app/bin/main . \
    && mkdir /app/data-skeleton

# Runtime — distroless static (audit M9): non-root (uid 65532), no shell, no
# package manager, no interpreters; CA roots and tzdata included. Stdio
# upstreams needing an interpreter (npx/uvx) must run as a separate service
# or in a custom image.
FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5

COPY --from=builder /app/bin/main /usr/local/bin/mcp-oauth-gateway
# /data owned by nonroot so a fresh named volume inherits the ownership.
COPY --from=builder --chown=nonroot:nonroot /app/data-skeleton /data

# Non-privileged defaults: a non-root container cannot bind :80/:443 —
# publish host ports onto these instead (e.g. "443:8443").
ENV DATA_PATH=/data \
    LISTEN=:8080 \
    TLS_LISTEN=:8443

USER nonroot

# The binary probes its own /healthz (no curl/shell in the image); the
# plain-HTTP listener serves /healthz in every TLS mode.
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD ["/usr/local/bin/mcp-oauth-gateway", "healthcheck"]

ENTRYPOINT [ "/usr/local/bin/mcp-oauth-gateway" ]
