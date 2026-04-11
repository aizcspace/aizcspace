# GAAS Platform 快速部署指南

本指南帮助您在几分钟内快速部署 GAAS Platform，涵盖 Docker Compose 本地开发和生产环境快速启动。

## 目录

- [前置要求](#前置要求)
- [Docker Compose 部署](#docker-compose-部署)
- [本地开发环境](#本地开发环境)
- [验证安装](#验证安装)
- [下一步](#下一步)

---

## 前置要求

### 系统要求

| 组件 | 最低配置 | 推荐配置 |
|------|----------|----------|
| CPU | 4 核 | 8 核+ |
| 内存 | 8 GB | 16 GB+ |
| 磁盘 | 50 GB SSD | 100 GB+ SSD |
| 网络 | 10 Mbps | 100 Mbps+ |

### 软件依赖

```bash
# Docker 20.10+
docker --version

# Docker Compose 2.0+
docker compose version

# Git
git --version

# curl (用于健康检查)
curl --version
```

### 安装 Docker (如未安装)

**Ubuntu/Debian:**
```bash
# 添加 Docker 官方 GPG 密钥
curl -fsSL https://download.docker.com/linux/ubuntu/gpg | sudo gpg --dearmor -o /usr/share/keyrings/docker-archive-keyring.gpg

# 添加 Docker 软件源
echo "deb [arch=$(dpkg --print-architecture) signed-by=/usr/share/keyrings/docker-archive-keyring.gpg] https://download.docker.com/linux/ubuntu $(lsb_release -cs) stable" | sudo tee /etc/apt/sources.list.d/docker.list > /dev/null

# 安装 Docker
sudo apt-get update
sudo apt-get install -y docker-ce docker-ce-cli containerd.io docker-compose-plugin

# 验证安装
sudo docker run hello-world
```

**macOS:**
```bash
# 使用 Homebrew 安装
brew install --cask docker

# 启动 Docker Desktop
open -a Docker
```

**Windows:**
下载并安装 [Docker Desktop for Windows](https://docs.docker.com/desktop/install/windows-install/)

---

## Docker Compose 部署

### 1. 克隆代码仓库

```bash
# 克隆 GAAS Platform 仓库
git clone https://github.com/your-org/gaas-platform.git
cd gaas-platform

# 切换到最新稳定分支
git checkout main
```

### 2. 创建环境配置

```bash
# 复制环境变量模板
cp .env.example .env

# 编辑环境变量
nano .env
```

**必需的环境变量:**

```bash
# 基础配置
GAAS_VERSION=latest
GAAS_ENV=production
GAAS_DOMAIN=your-domain.com

# 数据库配置
DATABASE_URL=postgresql://postgres:your-password@postgres:5432/gaas?sslmode=disable
REDIS_URL=redis://redis:6379/0

# JWT 密钥 (请替换为强密码)
JWT_SECRET=your-super-secret-jwt-key-min-32-chars

# 区块链配置 (可选)
APTOS_NODE_URL=https://fullnode.mainnet.aptoslabs.com
APTOS_PRIVATE_KEY=your-private-key

# AI 服务配置 (可选)
OPENAI_API_KEY=your-openai-api-key
ANTHROPIC_API_KEY=your-anthropic-api-key
```

### 3. 启动服务

```bash
# 使用 Docker Compose 启动所有服务
docker compose up -d

# 查看启动状态
docker compose ps

# 查看日志
docker compose logs -f
```

### 4. 服务端口说明

| 服务 | 端口 | 访问地址 | 说明 |
|------|------|----------|------|
| Frontend | 3000 | http://localhost:3000 | Web 前端 |
| Backend API | 8080 | http://localhost:8080 | API 服务 |
| Bifrost Gateway | 7080 | http://localhost:7080 | AI Gateway |
| Keycloak | 7082 | http://localhost:7082 | 认证服务 |
| PostgreSQL | 5432 | localhost:5432 | 数据库 |
| Redis | 6379 | localhost:6379 | 缓存 |
| MinIO | 9000/9001 | http://localhost:9001 | 对象存储 |
| NATS | 4222 | localhost:4222 | 消息队列 |

---

## 本地开发环境

### 开发模式启动

```bash
# 启动开发环境 (包含热重载)
docker compose -f docker-compose.yml -f docker-compose.dev.yml up -d

# 仅启动基础设施服务
docker compose up -d postgres redis minio nats

# 本地启动后端 (在 backend 目录)
cd backend
go run cmd/server/main.go

# 本地启动前端 (在 frontend 目录)
cd frontend
npm install
npm run dev
```

### 开发环境配置

**docker-compose.dev.yml:**

```yaml
version: '3.8'

services:
  backend:
    volumes:
      - ./backend:/app
      - /app/vendor
    environment:
      - SERVER_MODE=development
      - DEBUG=true
    command: ["go", "run", "cmd/server/main.go"]

  frontend:
    build:
      target: development
    volumes:
      - ./frontend:/app
      - /app/node_modules
    environment:
      - NODE_ENV=development
      - VITE_HMR=true
    ports:
      - "5173:5173"
    command: ["npm", "run", "dev"]
```

### 调试工具

```bash
# 进入容器调试
docker exec -it gaas-backend sh
docker exec -it gaas-frontend sh

# 查看容器资源使用
docker stats

# 查看网络
docker network ls
docker network inspect gaas-platform_default
```

---

## 验证安装

### 1. 健康检查

```bash
# 检查后端服务健康状态
curl -s http://localhost:8080/health | jq .

# 预期输出:
{
  "status": "healthy",
  "timestamp": "2024-01-15T10:30:00Z",
  "version": "v1.0.0",
  "services": {
    "database": "connected",
    "redis": "connected",
    "nats": "connected"
  }
}

# 检查前端服务
curl -s http://localhost:3000 | head -20

# 检查 Bifrost Gateway
curl -s http://localhost:7080/health
```

### 2. API 测试

```bash
# 获取 API 版本信息
curl -s http://localhost:8080/api/v1/version | jq .

# 注册用户 (示例)
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "SecurePass123!",
    "username": "testuser"
  }'

# 登录
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "SecurePass123!"
  }'
```

### 3. 数据库连接验证

```bash
# 连接 PostgreSQL
docker exec -it gaas-postgres psql -U postgres -d gaas

# 在 psql 中执行:\dt  # 列出所有表
\q  # 退出

# 连接 Redis
docker exec -it gaas-redis redis-cli ping
# 预期输出: PONG

# 检查 MinIO
docker exec -it gaas-minio mc alias set local http://localhost:9000 minioadmin minioadmin
docker exec -it gaas-minio mc ls local/
```

### 4. Web 界面访问

1. **Frontend**: http://localhost:3000
   - 应该看到 GAAS Platform 登录页面

2. **Keycloak Admin**: http://localhost:7082/admin
   - 默认账号: admin / admin
   - 用于管理用户和认证

3. **MinIO Console**: http://localhost:9001
   - 默认账号: minioadmin / minioadmin
   - 用于管理对象存储

4. **Bifrost Gateway**: http://localhost:7081
   - AI Gateway 管理界面

### 5. 常见问题排查

**服务启动失败:**
```bash
# 查看详细日志
docker compose logs --tail=100 [service-name]

# 重启服务
docker compose restart [service-name]

# 重建容器
docker compose up -d --build [service-name]
```

**端口冲突:**
```bash
# 检查端口占用
sudo lsof -i :8080
sudo lsof -i :3000

# 修改 docker-compose.yml 中的端口映射
ports:
  - "8081:8080"  # 将主机端口改为 8081
```

**数据库连接失败:**
```bash
# 重置数据库
docker compose down -v  # 删除卷
docker compose up -d postgres

# 重新运行迁移
docker exec gaas-backend ./migrate -database "${DATABASE_URL}" -path /migrations up
```

---

## 下一步

### 生产环境部署

- 阅读 [Kubernetes 部署指南](./kubernetes.md)
- 配置 [监控和告警](./monitoring.md)
- 了解 [安全配置](./security.md)

### 开发和贡献

- 查看 [API 文档](../api/README.md)
- 了解 [架构设计](../architecture/README.md)
- 参与 [贡献指南](../guides/contributing.md)

### 获取支持

- 文档: https://docs.gaas-platform.io
- GitHub Issues: https://github.com/your-org/gaas-platform/issues
- Discord: https://discord.gg/gaas-platform

---

## 附录

### Docker Compose 完整配置

```yaml
version: '3.8'

services:
  # Frontend 服务
  frontend:
    image: gaas-platform/frontend:${GAAS_VERSION:-latest}
    container_name: gaas-frontend
    ports:
      - "3000:80"
    environment:
      - API_URL=http://localhost:8080
    depends_on:
      - backend
    networks:
      - gaas-network
    restart: unless-stopped

  # Backend 服务
  backend:
    image: gaas-platform/backend:${GAAS_VERSION:-latest}
    container_name: gaas-backend
    ports:
      - "8080:8080"
    environment:
      - SERVER_PORT=8080
      - SERVER_MODE=production
      - DATABASE_URL=${DATABASE_URL}
      - REDIS_URL=${REDIS_URL}
      - JWT_SECRET=${JWT_SECRET}
    depends_on:
      postgres:
        condition: service_healthy
      redis:
        condition: service_healthy
    networks:
      - gaas-network
    restart: unless-stopped
    healthcheck:
      test: ["CMD", "wget", "--no-verbose", "--tries=1", "--spider", "http://localhost:8080/health"]
      interval: 30s
      timeout: 10s
      retries: 3

  # Bifrost AI Gateway
  bifrost:
    image: gaas-platform/bifrost:${GAAS_VERSION:-latest}
    container_name: gaas-bifrost
    ports:
      - "7080:7080"
      - "7081:7081"
    environment:
      - BIFROST_PORT=7080
      - BIFROST_UI_PORT=7081
      - DATABASE_URL=${DATABASE_URL}
      - REDIS_URL=${REDIS_URL}
    depends_on:
      - postgres
      - redis
    networks:
      - gaas-network
    restart: unless-stopped

  # PostgreSQL 数据库
  postgres:
    image: postgres:16-alpine
    container_name: gaas-postgres
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: ${POSTGRES_PASSWORD:-postgres}
      POSTGRES_DB: gaas
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./backend/migrations:/docker-entrypoint-initdb.d
    networks:
      - gaas-network
    restart: unless-stopped
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U postgres"]
      interval: 10s
      timeout: 5s
      retries: 5

  # Redis 缓存
  redis:
    image: redis:7-alpine
    container_name: gaas-redis
    ports:
      - "6379:6379"
    volumes:
      - redis_data:/data
    networks:
      - gaas-network
    restart: unless-stopped
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 10s
      timeout: 3s
      retries: 5

  # MinIO 对象存储
  minio:
    image: minio/minio:latest
    container_name: gaas-minio
    command: server /data --console-address ":9001"
    environment:
      MINIO_ROOT_USER: ${MINIO_ROOT_USER:-minioadmin}
      MINIO_ROOT_PASSWORD: ${MINIO_ROOT_PASSWORD:-minioadmin}
    ports:
      - "9000:9000"
      - "9001:9001"
    volumes:
      - minio_data:/data
    networks:
      - gaas-network
    restart: unless-stopped

  # NATS 消息队列
  nats:
    image: nats:2-alpine
    container_name: gaas-nats
    command: "-js -m 8222"
    ports:
      - "4222:4222"
      - "8222:8222"
    networks:
      - gaas-network
    restart: unless-stopped

volumes:
  postgres_data:
  redis_data:
  minio_data:

networks:
  gaas-network:
    driver: bridge
```

### 一键安装脚本

```bash
#!/bin/bash
# install.sh - GAAS Platform 一键安装脚本

set -e

echo "=== GAAS Platform 安装脚本 ==="

# 检查 Docker
if ! command -v docker &> /dev/null; then
    echo "错误: Docker 未安装"
    exit 1
fi

# 检查 Docker Compose
if ! command -v docker compose &> /dev/null; then
    echo "错误: Docker Compose 未安装"
    exit 1
fi

# 创建目录
mkdir -p gaas-platform && cd gaas-platform

# 下载配置文件
echo "下载配置文件..."
curl -fsSL https://raw.githubusercontent.com/your-org/gaas-platform/main/docker-compose.yml -o docker-compose.yml
curl -fsSL https://raw.githubusercontent.com/your-org/gaas-platform/main/.env.example -o .env

# 提示用户编辑配置
echo "请编辑 .env 文件配置环境变量"
read -p "按 Enter 键继续..."

# 启动服务
echo "启动 GAAS Platform..."
docker compose pull
docker compose up -d

# 等待服务启动
echo "等待服务启动..."
sleep 30

# 健康检查
echo "检查服务健康状态..."
if curl -s http://localhost:8080/health > /dev/null; then
    echo "✓ 服务启动成功!"
    echo "Frontend: http://localhost:3000"
    echo "API: http://localhost:8080"
else
    echo "✗ 服务启动失败，请检查日志"
    docker compose logs
    exit 1
fi

echo "=== 安装完成 ==="
```

---

**文档版本**: v1.0.0
**最后更新**: 2024-01-15
**维护者**: GAAS Platform Team
