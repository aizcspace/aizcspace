# GAAS Platform Gateway Dockerfile
# Uses pre-built binary

FROM alpine:latest

# Install CA certificates and timezone data
RUN apk --no-cache add ca-certificates tzdata libc6-compat

WORKDIR /root/

# Copy pre-built binary
COPY bin/gateway /server

# Expose ports
EXPOSE 8080 9090

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Run the service
ENTRYPOINT ["/server"]
