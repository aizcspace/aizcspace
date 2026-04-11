# Frontend Web Application Dockerfile
# React 19 + Vite 7 + TypeScript 5.8

# 构建阶段
FROM registry.aizcspace.com/gaas/node:20-alpine AS builder

WORKDIR /app

# 安装依赖
RUN apk add --no-cache git

# 复制 package 文件
COPY frontend/package*.json ./

# 复制 .npmrc（如果存在）
RUN if [ -f frontend/.npmrc ]; then cp frontend/.npmrc ./; fi

# 安装依赖 - 强制安装 rollup 原生模块和 aptos 相关依赖
RUN npm install --legacy-peer-deps && \
    npm install @rollup/rollup-linux-x64-musl @aptos-labs/ts-sdk @wallet-standard/core @telegram-apps/bridge --save-optional --legacy-peer-deps

# 复制源代码
COPY frontend/ .

# 构建应用
RUN npm run build

# 生产阶段 - Nginx
FROM registry.aizcspace.com/gaas/nginx:alpine

# 安装安全更新
RUN apk upgrade --no-cache

# 复制 Nginx 配置
COPY deploy/docker/frontend/nginx.conf /etc/nginx/nginx.conf
COPY deploy/docker/frontend/default.conf /etc/nginx/conf.d/default.conf

# 从构建阶段复制静态文件
COPY --from=builder /app/dist /usr/share/nginx/html

# 创建非 root 用户运行 Nginx
RUN addgroup -g 1000 -S gaas && \
    adduser -u 1000 -S gaas -G gaas && \
    chown -R gaas:gaas /usr/share/nginx/html && \
    chown -R gaas:gaas /var/cache/nginx && \
    chown -R gaas:gaas /var/log/nginx && \
    chown -R gaas:gaas /etc/nginx/conf.d && \
    touch /var/run/nginx.pid && \
    chown -R gaas:gaas /var/run/nginx.pid

# 切换到非 root 用户
USER gaas

# 暴露端口
EXPOSE 8080

# 健康检查
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/ || exit 1

# 启动 Nginx
CMD ["nginx", "-g", "daemon off;"]
