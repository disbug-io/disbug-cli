# Image for MCP directories that build and start the server in a container to
# check it (Glama does). It is not an install method: Homebrew, Scoop and the
# release binaries are. Keep the Go version equal to the toolchain line in go.mod.
FROM golang:1.26.12-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath \
    -ldflags "-s -w -X github.com/disbug-io/disbug-cli/internal/cmd.version=${VERSION}" \
    -o /out/disbug ./cmd/disbug

FROM gcr.io/distroless/static-debian12:nonroot
# Same name as in server.json. The MCP Registry checks this label if the
# image is ever listed there as a package.
LABEL io.modelcontextprotocol.server.name="io.github.disbug-io/disbug"
LABEL org.opencontainers.image.source="https://github.com/disbug-io/disbug-cli"
LABEL org.opencontainers.image.licenses="MIT"
COPY --from=build /out/disbug /usr/local/bin/disbug
ENV DISBUG_NO_UPDATE_CHECK=1
ENTRYPOINT ["disbug", "mcp"]
