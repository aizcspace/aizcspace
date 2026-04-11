# Build stage
FROM golang:1.23-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates tzdata

# Set working directory
WORKDIR /build

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s" \
    -o /build/ingestion-worker \
    ./cmd/ingestion-worker

# Final stage using debian for glibc compatibility
FROM debian:12-slim

# Install runtime dependencies
RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    wget \
    && rm -rf /var/lib/apt/lists/*

# Create non-root user
RUN groupadd -g 1000 ingestion && \
    useradd -u 1000 -g ingestion -s /bin/sh ingestion

# Set working directory
WORKDIR /app

# Copy pre-built binary
COPY --from=builder /build/ingestion-worker .

# Set ownership
RUN chown -R ingestion:ingestion /app && chmod +x /app/ingestion-worker

# Switch to non-root user
USER ingestion

# Expose port (for health checks)
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Run the binary
ENTRYPOINT ["/app/ingestion-worker"]
