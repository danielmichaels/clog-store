# Build stage
FROM golang:1.25.1-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY . .

# Build binary (no CGO required with modernc.org/sqlite)
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -ldflags="-s -w" -o clog-store ./cmd/clog-store

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/clog-store .

# Create data directory
RUN mkdir -p /data

# Volume for database persistence
VOLUME /data

# Run as non-root user
RUN addgroup -g 1000 clog && \
    adduser -D -u 1000 -G clog clog && \
    chown -R clog:clog /app /data

USER clog

# Default command
CMD ["./clog-store"]
