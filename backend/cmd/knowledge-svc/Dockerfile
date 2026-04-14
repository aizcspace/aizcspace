# GAAS Platform Knowledge Service Dockerfile
# Uses pre-built binary

FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /root/

COPY bin/knowledge-svc /server

EXPOSE 8080 9090

ENTRYPOINT ["/server"]
