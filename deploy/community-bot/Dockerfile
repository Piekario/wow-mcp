# Community bot image. Build context is the repository root:
#   docker build -f deploy/community-bot/Dockerfile --build-arg VERSION=1.2.3 .
FROM --platform=$BUILDPLATFORM golang:1.26 AS build
ARG VERSION=dev
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src/server
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server/ ./
# Pure-Go SQLite (modernc.org/sqlite): no cgo, so the binary runs on a static base image.
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" \
    -o /out/community-bot ./cmd/community-bot

FROM gcr.io/distroless/static-debian12:nonroot
ARG VERSION=dev
LABEL org.opencontainers.image.title="wow-mcp community bot" \
      org.opencontainers.image.description="Discord community bot for the wow-mcp project" \
      org.opencontainers.image.source="https://github.com/Piekario/wow-mcp" \
      org.opencontainers.image.licenses="GPL-3.0-or-later" \
      org.opencontainers.image.version="${VERSION}"
COPY --from=build /out/community-bot /community-bot
USER 65532:65532
ENTRYPOINT ["/community-bot"]
