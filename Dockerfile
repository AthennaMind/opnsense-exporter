FROM --platform=${BUILDPLATFORM:-linux/amd64} golang:1.27.3 AS build

ARG TARGETPLATFORM
ARG BUILDPLATFORM
ARG TARGETOS
ARG TARGETARCH
ARG TARGETVARIANT
ARG Version

# Build from vendor/ only: no module proxy, no toolchain download, no
# telemetry.
ENV GOFLAGS=-mod=vendor GOPROXY=off GOTOOLCHAIN=local
RUN go telemetry off

WORKDIR /go/src/github.com/AthennaMind/opnsense-exporter
COPY . .

# GOARM comes from the platform variant: linux/arm/v6 builds for ARMv6.
# Without it Go builds for ARMv7, which does not run on ARMv6 boards.
RUN GOOS=${TARGETOS} GOARCH=${TARGETARCH} GOARM=${TARGETVARIANT#v} CGO_ENABLED=0 \
  go build \
  -tags osusergo,netgo \
  -ldflags "-s -w -X main.version=${Version}" \
  -o /usr/bin/opnsense-exporter .

FROM --platform=${BUILDPLATFORM:-linux/amd64} gcr.io/distroless/static-debian12:latest

ARG Version

LABEL org.opencontainers.image.source=https://github.com/AthennaMind/opnsense-exporter
LABEL org.opencontainers.image.version=${Version}
LABEL org.opencontainers.image.authors="The AthennaMind Authors admins@athennamind.com"
LABEL org.opencontainers.image.title="OPNsense Prometheus Exporter"
LABEL org.opencontainers.image.description="Prometheus exporter for OPNsense"

COPY --from=build /usr/bin/opnsense-exporter /
EXPOSE 8080
ENTRYPOINT ["/opnsense-exporter"]
