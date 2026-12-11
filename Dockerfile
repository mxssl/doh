# syntax=docker/dockerfile:1

# Base images are pinned by digest for reproducible, tamper-resistant builds.
# Dependabot keeps both the tags and the digests up to date.
FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine3.25@sha256:373193bcdbf03ded14f4fce730caddd5fd877bebf719d7829c50a75589e45c8d AS builder

ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev
ARG COMMIT=none

WORKDIR /src

# Copy go.mod and go.sum first to leverage Docker layer caching
COPY go.mod go.sum ./

RUN --mount=type=cache,target=/go/pkg/mod \
	go mod download && go mod verify

COPY . .

# Build a static, stripped binary for the target platform
RUN --mount=type=cache,target=/go/pkg/mod \
	--mount=type=cache,target=/root/.cache/go-build \
	CGO_ENABLED=0 \
	GOOS=${TARGETOS} \
	GOARCH=${TARGETARCH} \
	go build \
	-trimpath \
	-ldflags="-s -w -X main.version=${VERSION} -X main.commit=${COMMIT}" \
	-o /out/doh \
	.

# Distroless static: no shell, no package manager, CA certificates included,
# runs as an unprivileged user (uid 65532) by default.
FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5

LABEL org.opencontainers.image.title="doh" \
	org.opencontainers.image.description="Simple DNS over HTTPS CLI client" \
	org.opencontainers.image.source="https://github.com/mxssl/doh" \
	org.opencontainers.image.licenses="Unlicense" \
	org.opencontainers.image.vendor="mxssl"

COPY --from=builder /out/doh /usr/local/bin/doh

USER nonroot:nonroot

ENTRYPOINT ["/usr/local/bin/doh"]
