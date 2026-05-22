# Starter Dockerfile for a Go service. Builds a static binary into a minimal,
# non-root final image. Copy to the repo root as `Dockerfile` and adjust CHANGE.
# Contract: the server must bind 0.0.0.0:<PORT>, and proxy.app_port must match.

ARG GO_VERSION=1.23
FROM golang:${GO_VERSION} AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /app ./cmd/server   # CHANGE to your main package path

FROM gcr.io/distroless/static-debian12
COPY --from=build /app /app
USER nonroot:nonroot
EXPOSE 8080                            # CHANGE to your port; set proxy.app_port to the same
ENTRYPOINT ["/app"]                    # server must bind 0.0.0.0:8080
