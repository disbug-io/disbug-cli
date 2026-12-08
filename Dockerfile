# Image for MCP directories that run the server in a container (the official
# MCP Registry's OCI package type, Glama's checks). Homebrew and Scoop stay the
# normal install. Keep the Go version equal to the toolchain line in go.mod.
FROM golang:1.26.11-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath \
    -ldflags "-s -w -X github.com/disbug-io/disbug-cli/internal/cmd.version=${VERSION}" \
    -o /out/disbug ./cmd/disbug

FROM gcr.io/distroless/static-debian12:nonroot
# The MCP Registry checks this label against the name in server.json.
LABEL io.modelcontextprotocol.server.name="io.github.disbug-io/disbug"
LABEL org.opencontainers.image.source="https://github.com/disbug-io/disbug-cli"
LABEL org.opencontainers.image.licenses="MIT"
COPY --from=build /out/disbug /usr/local/bin/disbug
ENV DISBUG_NO_UPDATE_CHECK=1
ENTRYPOINT ["disbug", "mcp"]
