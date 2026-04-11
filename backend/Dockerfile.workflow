# GAAS Platform Workflow Service Dockerfile
FROM registry.aizcspace.com/gaas/alpine:latest

# Install CA certificates, timezone data, and glibc compatibility
RUN apk add --no-cache ca-certificates tzdata libc6-compat

# Copy pre-built binary
COPY workflow-server /server

# Expose ports (HTTP and gRPC)
EXPOSE 8080 9090

# Run
ENTRYPOINT ["/server"]
