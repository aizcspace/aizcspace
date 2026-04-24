# GAAS Platform Federated Learning Service Dockerfile

FROM registry.aizcspace.com/gaas/golang:1.24-alpine AS builder

WORKDIR /app

# 安装构建依赖
RUN apk add --no-cache git ca-certificates tzdata

# 复制 go.mod 和 go.sum
COPY backend/go.mod backend/go.sum ./

# 配置 Go 代理
ENV GOPROXY=https://goproxy.cn,https://proxy.golang.org,direct
ENV GOSUMDB=off
ENV GOTOOLCHAIN=auto

# 下载依赖
RUN go mod download || true

# 复制源代码
COPY backend/ .

# 编译应用
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-w -s" \
    -o federated-svc cmd/federated-svc/main.go

# 运行时镜像
FROM registry.aizcspace.com/gaas/alpine:3.19

RUN apk --no-cache add ca-certificates tzdata

# 创建非 root 用户
RUN addgroup -g 1000 gaas && \
    adduser -D -u 1000 -G gaas gaas

WORKDIR /app

# 从 builder 复制编译产物
COPY --from=builder /app/federated-svc .

# 设置权限
RUN chown -R gaas:gaas /app

# 切换到非 root 用户
USER gaas

# 暴露端口
EXPOSE 8080 9090

# 健康检查
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health/live || exit 1

# 启动命令
CMD ["./federated-svc"]
