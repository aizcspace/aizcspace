# DeerFlow AI Agent Platform Dockerfile
# 参考: https://github.com/deer-flow/agent-platform

FROM registry.aizcspace.com/gaas/python:3.12-slim AS builder

WORKDIR /app

# 安装构建依赖
RUN apt-get update && apt-get install -y --no-install-recommends \
    build-essential \
    git \
    curl \
    ca-certificates \
    && rm -rf /var/lib/apt/lists/*

# 安装 uv
COPY --from=ghcr.io/astral-sh/uv:0.7.20 /uv /uvx /usr/local/bin/

# 复制本地 DeerFlow 源码
COPY backend ./backend
COPY skills ./skills

# 创建虚拟环境并安装依赖
RUN cd backend && uv sync --no-dev

# 运行时镜像
FROM registry.aizcspace.com/gaas/python:3.12-slim

RUN apt-get update && apt-get install -y --no-install-recommends \
    curl \
    ca-certificates \
    && rm -rf /var/lib/apt/lists/*

# 安装 uv
COPY --from=ghcr.io/astral-sh/uv:0.7.20 /uv /uvx /usr/local/bin/

# 创建非 root 用户
RUN groupadd -g 1000 deerflow && \
    useradd -u 1000 -g deerflow -s /bin/bash -m deerflow

WORKDIR /app

# 从 builder 复制虚拟环境和代码
COPY --from=builder /app/backend /app/backend
COPY --from=builder /app/skills /app/skills
COPY --from=builder /root/.cache/uv /root/.cache/uv

# 设置权限
RUN chown -R deerflow:deerflow /app

# 切换到非 root 用户
USER deerflow

WORKDIR /app/backend

# 暴露端口
EXPOSE 2026

# 健康检查
HEALTHCHECK --interval=30s --timeout=3s --start-period=30s --retries=3 \
    CMD curl -f http://localhost:2026/health || exit 1

# 启动命令
ENV PYTHONPATH=/app/backend
CMD ["uv", "run", "--", "uvicorn", "app.gateway.app:app", "--host", "0.0.0.0", "--port", "2026"]
