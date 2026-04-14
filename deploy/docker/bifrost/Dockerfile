# Bifrost AI Gateway Dockerfile
# 参考: https://github.com/bifrost-ai/gateway

FROM registry.aizcspace.com/gaas/golang:1.25-alpine AS builder

WORKDIR /app

# 安装依赖
RUN apk add --no-cache git ca-certificates tzdata

# 克隆 Bifrost 源码
ARG HTTP_PROXY
ENV HTTP_PROXY=${HTTP_PROXY}
ENV HTTPS_PROXY=${HTTP_PROXY}
RUN git config --global url."https://".insteadOf "git://" && \
    git clone --depth 1 https://github.com/bifrost-ai/gateway.git .

# 下载依赖并编译
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-w -s" \
    -o bifrost-gateway cmd/server/main.go

# 运行时镜像
FROM registry.aizcspace.com/gaas/alpine:3.19

RUN apk --no-cache add ca-certificates tzdata curl

# 创建非 root 用户
RUN addgroup -g 1000 bifrost && \
    adduser -D -u 1000 -G bifrost bifrost

WORKDIR /app

# 复制编译产物
COPY --from=builder /app/bifrost-gateway .
COPY --from=builder /app/config.yaml ./config.yaml

# 创建数据目录
RUN mkdir -p /app/data && chown -R bifrost:bifrost /app

# 切换到非 root 用户
USER bifrost

# 暴露端口
EXPOSE 8080

# 健康检查
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
    CMD curl -f http://localhost:8080/health || exit 1

# 启动命令
CMD ["./bifrost-gateway", "--config", "config.yaml"]
