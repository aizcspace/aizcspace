# GAAS Platform Marketplace Service Dockerfile
FROM registry.aizcspace.com/gaas/golang:1.24-alpine AS builder

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache git ca-certificates tzdata

# Copy go.mod and go.sum
COPY backend/go.mod backend/go.sum ./

# Configure Go proxy
ENV GOPROXY=https://goproxy.cn,https://proxy.golang.org,direct
ENV GOSUMDB=off

# Download dependencies
RUN go mod download || true

# Copy source code
COPY backend/ .

# Build the marketplace service
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-w -s" \
    -o marketplace-svc cmd/marketplace-svc/main.go

# Runtime image
FROM registry.aizcspace.com/gaas/alpine:3.19

RUN apk --no-cache add ca-certificates tzdata

# Create non-root user
RUN addgroup -g 1000 gaas && \
    adduser -D -u 1000 -G gaas gaas

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/marketplace-svc .

# Set permissions
RUN chown -R gaas:gaas /app

USER gaas

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

CMD ["./marketplace-svc"]
