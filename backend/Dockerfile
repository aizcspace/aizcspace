# GAAS Platform Backend Dockerfile
FROM registry.aizcspace.com/gaas/alpine:latest

# Install CA certificates, timezone data, and glibc compatibility
RUN apk add --no-cache ca-certificates tzdata libc6-compat

# Copy pre-built binary
COPY server /server

# Expose port
EXPOSE 8080

# Run
ENTRYPOINT ["/server"]
