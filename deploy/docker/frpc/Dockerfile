# Edge Host FRPC (Fast Reverse Proxy Client) Dockerfile
# 用于边缘节点连接中心服务器

FROM registry.aizcspace.com/gaas/alpine:3.19

# 安装 FRPC
RUN apk add --no-cache curl tar && \
    FRPC_VERSION=$(curl -s https://api.github.com/repos/fatedier/frp/releases/latest | grep tag_name | cut -d '"' -f 4) && \
    curl -L -o frp.tar.gz "https://github.com/fatedier/frp/releases/download/${FRPC_VERSION}/frp_${FRPC_VERSION#v}_linux_amd64.tar.gz" && \
    tar -xzf frp.tar.gz && \
    mv frp_*/frpc /usr/local/bin/frpc && \
    rm -rf frp_* frp.tar.gz && \
    apk del curl tar

# 创建非 root 用户
RUN addgroup -g 1000 frpc && \
    adduser -D -u 1000 -G frpc frpc

# 创建配置目录
RUN mkdir -p /etc/frp && chown -R frpc:frpc /etc/frp

WORKDIR /etc/frp

# 复制入口脚本
COPY deploy/docker/frpc/entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

# 切换到非 root 用户
USER frpc

# 暴露端口（FRPC 不需要暴露端口，通过反向连接）

# 健康检查
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD pgrep frpc || exit 1

# 启动命令
ENTRYPOINT ["/entrypoint.sh"]
CMD ["frpc", "-c", "/etc/frp/frpc.ini"]
