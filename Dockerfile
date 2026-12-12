# Compatibility Dockerfile: builds the Go API image.
# Full deployments should use docker-compose.yml and build/*.Dockerfile.
FROM golang:1.21-alpine AS builder

WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/lake-api ./cmd/server
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/lake-init ./cmd/lake-init

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata wget \
    && addgroup -S lake \
    && adduser -S -G lake lake
WORKDIR /app
COPY --from=builder /out/lake-api /app/lake-api
COPY --from=builder /out/lake-init /app/lake-init
COPY --from=builder /src/data /app/data
COPY --from=builder /src/scripts /app/scripts
RUN chown -R lake:lake /app
USER lake
EXPOSE 9080
CMD ["/app/lake-api"]
