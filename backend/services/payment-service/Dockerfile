# syntax=docker/dockerfile:1.7
ARG GO_VERSION=1.26.12
FROM golang:${GO_VERSION}-alpine AS build
WORKDIR /src
COPY backend/shared ./backend/shared
COPY backend/proto-gen ./backend/proto-gen
COPY backend/services/payment-service ./backend/services/payment-service
WORKDIR /src/backend/services/payment-service
# Keep downloaded Go modules available to the compile steps below.
RUN --mount=type=cache,target=/go/pkg/mod go mod download
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/service ./cmd/server
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/reconciliation ./cmd/reconciliation
# Only the compiled programs and runtime files go into the final image.
FROM alpine:3.21
RUN apk add --no-cache --upgrade busybox busybox-binsh ssl_client && addgroup -S app && adduser -S -G app app
WORKDIR /app
COPY --from=build /out/service /app/service
COPY --from=build /out/reconciliation /app/reconciliation
USER app
EXPOSE 8080
ENTRYPOINT ["/app/service"]
