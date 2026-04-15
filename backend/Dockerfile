# GAAS Platform Backend - Unified Dockerfile
# Supports all backend services via BUILD_ARG
#
# Usage Examples:
#   docker build --build-arg BINARY_NAME=server -t registry.aizcspace.com/gaas/backend:latest .
#   docker build --build-arg BINARY_NAME=gateway -t registry.aizcspace.com/gaas/gateway:latest .
#   docker build --build-arg BINARY_NAME=user-svc -t registry.aizcspace.com/gaas/user-svc:latest .

FROM alpine:3.19

# Install CA certificates, timezone data, and glibc compatibility
RUN apk --no-cache add ca-certificates tzdata libc6-compat wget

# Create non-root user
RUN addgroup -g 1000 gaas && \
    adduser -D -u 1000 -G gaas gaas

# Build argument: name of the pre-built binary to copy
ARG BINARY_NAME=server

# Copy pre-built binary (must be built locally with CGO_ENABLED=0 GOOS=linux GOARCH=amd64)
COPY ${BINARY_NAME} /server

# Switch to non-root user
USER gaas

# Expose ports
EXPOSE 8080 9090

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Run
ENTRYPOINT ["/server"]
