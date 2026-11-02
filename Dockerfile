# Build stage: static binary, no cgo, no shell in the final image.
FROM golang:1.27-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/nerau ./cmd/nerau

# Runtime stage: CA roots for HTTPS RPC/APIs, timezone data, non-root user.
FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S nerau \
    && adduser -S -G nerau -H -h /app nerau

WORKDIR /app
COPY --from=builder /out/nerau /app/nerau

USER nerau
ENTRYPOINT ["/app/nerau"]
