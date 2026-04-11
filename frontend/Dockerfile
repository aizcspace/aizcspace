# GAAS Platform Frontend Dockerfile - Multi-stage Build
# 在容器内构建，确保环境变量正确

# Stage 1: Build
FROM registry.aizcspace.com/gaas/node:22-alpine AS builder

WORKDIR /app

# 安装依赖
COPY package*.json ./

# 删除可能存在的 node_modules 并重新安装（解决 musl 兼容性问题）
RUN rm -rf node_modules package-lock.json && \
    npm install --platform=linux --arch=x64 --libc=musl

# 复制源代码
COPY . .

# 设置构建环境变量
ARG VITE_API_URL=https://gateway.aizcspace.com
ARG VITE_KEYCLOAK_URL=https://auth.aizcspace.com
ARG VITE_KEYCLOAK_REALM=gaas-platform
ARG VITE_KEYCLOAK_CLIENT_ID=gaas-frontend
ARG VITE_GATEWAY_URL=https://gateway.aizcspace.com

ENV VITE_API_URL=${VITE_API_URL}
ENV VITE_KEYCLOAK_URL=${VITE_KEYCLOAK_URL}
ENV VITE_KEYCLOAK_REALM=${VITE_KEYCLOAK_REALM}
ENV VITE_KEYCLOAK_CLIENT_ID=${VITE_KEYCLOAK_CLIENT_ID}
ENV VITE_GATEWAY_URL=${VITE_GATEWAY_URL}

# 构建
RUN npm run build

# Stage 2: Production
FROM registry.aizcspace.com/gaas/nginx:alpine

# Copy built files from builder stage
COPY --from=builder /app/dist /usr/share/nginx/html

# Copy nginx configuration
COPY nginx.conf /etc/nginx/conf.d/default.conf

# Expose port
EXPOSE 80

# Start nginx
CMD ["nginx", "-g", "daemon off;"]
