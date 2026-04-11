# Scripts - 脚本工具集

## 📋 目录职责

Scripts 目录存放项目开发、部署、维护相关的脚本工具，用于自动化常见任务，提高开发效率。

**核心价值**:
1. 自动化重复性任务
2. 标准化开发流程
3. 简化部署和维护
4. 提高团队协作效率

## 目录结构

```
scripts/
├── generate_claude_configs.py      # 生成 CLAUDE.md 配置文件（Python）
├── generate-claude-configs.sh      # 生成 CLAUDE.md 配置文件（Shell）
├── deploy/                         # 部署脚本（待添加）
│   ├── deploy-dev.sh              # 部署到开发环境
│   ├── deploy-staging.sh          # 部署到测试环境
│   └── deploy-prod.sh             # 部署到生产环境
├── build/                          # 构建脚本（待添加）
│   ├── build-backend.sh           # 构建后端
│   ├── build-frontend.sh          # 构建前端
│   └── build-contracts.sh         # 编译智能合约
├── db/                             # 数据库脚本（待添加）
│   ├── migrate.sh                 # 数据库迁移
│   ├── seed.sh                    # 数据填充
│   └── backup.sh                  # 数据备份
├── test/                           # 测试脚本（待添加）
│   ├── run-tests.sh               # 运行所有测试
│   ├── run-unit-tests.sh          # 运行单元测试
│   └── run-e2e-tests.sh           # 运行 E2E 测试
└── utils/                          # 工具脚本（待添加）
    ├── clean.sh                   # 清理临时文件
    ├── format.sh                  # 代码格式化
    └── lint.sh                    # 代码检查
```

## 核心脚本

### 1. generate_claude_configs.py

**用途**: 自动生成项目各模块的 CLAUDE.md 配置文件

**功能**:
- 扫描项目目录结构
- 识别模块类型（backend, frontend, contracts 等）
- 生成标准化的 CLAUDE.md 模板
- 支持批量生成和更新

**使用方法**:
```bash
# 生成所有模块的 CLAUDE.md
python scripts/generate_claude_configs.py

# 生成指定模块的 CLAUDE.md
python scripts/generate_claude_configs.py --module backend/internal/token

# 更新现有的 CLAUDE.md
python scripts/generate_claude_configs.py --update

# 预览生成内容（不写入文件）
python scripts/generate_claude_configs.py --dry-run
```

**核心逻辑**:
```python
def generate_claude_config(module_path):
    """生成 CLAUDE.md 配置文件"""
    
    # 1. 分析模块类型
    module_type = detect_module_type(module_path)
    
    # 2. 读取模块信息
    module_info = analyze_module(module_path)
    
    # 3. 生成配置内容
    config = generate_config_content(module_type, module_info)
    
    # 4. 写入文件
    write_config_file(module_path, config)
    
    return config
```

**配置模板**:
- Backend 模块模板
- Frontend 模块模板
- Contracts 模块模板
- SDK 模块模板

### 2. generate-claude-configs.sh

**用途**: Shell 版本的 CLAUDE.md 生成脚本

**功能**:
- 与 Python 版本功能相同
- 适用于没有 Python 环境的场景
- 更轻量级，依赖更少

**使用方法**:
```bash
# 生成所有模块的 CLAUDE.md
./scripts/generate-claude-configs.sh

# 生成指定模块的 CLAUDE.md
./scripts/generate-claude-configs.sh backend/internal/token

# 更新现有的 CLAUDE.md
./scripts/generate-claude-configs.sh --update
```

## 计划添加的脚本

### 部署脚本 (deploy/)

#### deploy-dev.sh
```bash
#!/bin/bash
# 部署到开发环境

set -e

echo "🚀 部署到开发环境..."

# 1. 构建镜像
docker-compose -f docker-compose.dev.yml build

# 2. 启动服务
docker-compose -f docker-compose.dev.yml up -d

# 3. 运行数据库迁移
docker-compose -f docker-compose.dev.yml exec backend go run cmd/migrate/main.go up

# 4. 验证部署
./scripts/test/health-check.sh dev

echo "✅ 部署完成！"
```

#### deploy-staging.sh
```bash
#!/bin/bash
# 部署到测试环境

set -e

echo "🚀 部署到测试环境..."

# 1. 拉取最新代码
git pull origin develop

# 2. 构建镜像
docker build -t gaas-backend:staging -f backend/Dockerfile .
docker build -t gaas-frontend:staging -f frontend/Dockerfile .

# 3. 推送到镜像仓库
docker push gaas-backend:staging
docker push gaas-frontend:staging

# 4. 更新 Kubernetes 部署
kubectl set image deployment/gaas-backend gaas-backend=gaas-backend:staging -n staging
kubectl set image deployment/gaas-frontend gaas-frontend=gaas-frontend:staging -n staging

# 5. 等待部署完成
kubectl rollout status deployment/gaas-backend -n staging
kubectl rollout status deployment/gaas-frontend -n staging

echo "✅ 部署完成！"
```

#### deploy-prod.sh
```bash
#!/bin/bash
# 部署到生产环境

set -e

echo "🚀 部署到生产环境..."

# 1. 确认部署
read -p "确认部署到生产环境？(yes/no): " confirm
if [ "$confirm" != "yes" ]; then
    echo "❌ 部署已取消"
    exit 1
fi

# 2. 创建备份
./scripts/db/backup.sh prod

# 3. 拉取最新代码
git pull origin main

# 4. 构建镜像
docker build -t gaas-backend:$(git rev-parse --short HEAD) -f backend/Dockerfile .
docker build -t gaas-frontend:$(git rev-parse --short HEAD) -f frontend/Dockerfile .

# 5. 推送到镜像仓库
docker push gaas-backend:$(git rev-parse --short HEAD)
docker push gaas-frontend:$(git rev-parse --short HEAD)

# 6. 使用 Helm 部署
helm upgrade gaas ./helm/gaas-platform \
  --namespace production \
  --set backend.image.tag=$(git rev-parse --short HEAD) \
  --set frontend.image.tag=$(git rev-parse --short HEAD) \
  --wait

echo "✅ 部署完成！"
```

### 构建脚本 (build/)

#### build-backend.sh
```bash
#!/bin/bash
# 构建后端

set -e

echo "🔨 构建后端..."

cd backend

# 1. 安装依赖
go mod download

# 2. 运行测试
go test ./...

# 3. 构建二进制文件
go build -o bin/server cmd/server/main.go

# 4. 构建 Docker 镜像
docker build -t gaas-backend:latest .

echo "✅ 构建完成！"
```

#### build-frontend.sh
```bash
#!/bin/bash
# 构建前端

set -e

echo "🔨 构建前端..."

cd frontend

# 1. 安装依赖
npm install

# 2. 运行测试
npm run test

# 3. 构建生产版本
npm run build

# 4. 构建 Docker 镜像
docker build -t gaas-frontend:latest .

echo "✅ 构建完成！"
```

#### build-contracts.sh
```bash
#!/bin/bash
# 编译智能合约

set -e

echo "🔨 编译智能合约..."

cd contracts

# 1. 编译合约
aptos move compile

# 2. 运行测试
aptos move test

# 3. 生成 ABI
aptos move build --save-metadata

echo "✅ 编译完成！"
```

### 数据库脚本 (db/)

#### migrate.sh
```bash
#!/bin/bash
# 数据库迁移

set -e

ENV=${1:-dev}

echo "🗄️ 运行数据库迁移 ($ENV)..."

cd backend

# 运行迁移
go run cmd/migrate/main.go up

echo "✅ 迁移完成！"
```

#### seed.sh
```bash
#!/bin/bash
# 数据填充

set -e

ENV=${1:-dev}

echo "🌱 填充测试数据 ($ENV)..."

cd backend

# 运行数据填充
go run cmd/seed/main.go

echo "✅ 数据填充完成！"
```

#### backup.sh
```bash
#!/bin/bash
# 数据备份

set -e

ENV=${1:-dev}
BACKUP_DIR="./backups/$(date +%Y%m%d_%H%M%S)"

echo "💾 备份数据库 ($ENV)..."

# 创建备份目录
mkdir -p $BACKUP_DIR

# 备份 PostgreSQL
pg_dump -h $DB_HOST -U $DB_USER $DB_NAME > $BACKUP_DIR/postgres.sql

# 备份 Redis
redis-cli --rdb $BACKUP_DIR/redis.rdb

# 压缩备份
tar -czf $BACKUP_DIR.tar.gz $BACKUP_DIR
rm -rf $BACKUP_DIR

echo "✅ 备份完成: $BACKUP_DIR.tar.gz"
```

### 测试脚本 (test/)

#### run-tests.sh
```bash
#!/bin/bash
# 运行所有测试

set -e

echo "🧪 运行所有测试..."

# 1. 后端测试
echo "📦 后端测试..."
cd backend && go test ./... && cd ..

# 2. 前端测试
echo "🎨 前端测试..."
cd frontend && npm run test && cd ..

# 3. 智能合约测试
echo "📜 智能合约测试..."
cd contracts && aptos move test && cd ..

# 4. E2E 测试
echo "🌐 E2E 测试..."
cd frontend && npm run test:e2e && cd ..

echo "✅ 所有测试通过！"
```

### 工具脚本 (utils/)

#### clean.sh
```bash
#!/bin/bash
# 清理临时文件

set -e

echo "🧹 清理临时文件..."

# 清理后端
cd backend
rm -rf bin/
rm -rf tmp/
go clean
cd ..

# 清理前端
cd frontend
rm -rf dist/
rm -rf node_modules/.cache/
cd ..

# 清理 Docker
docker system prune -f

echo "✅ 清理完成！"
```

#### format.sh
```bash
#!/bin/bash
# 代码格式化

set -e

echo "✨ 格式化代码..."

# 格式化后端
cd backend
go fmt ./...
cd ..

# 格式化前端
cd frontend
npm run format
cd ..

# 格式化智能合约
cd contracts
aptos move fmt
cd ..

echo "✅ 格式化完成！"
```

#### lint.sh
```bash
#!/bin/bash
# 代码检查

set -e

echo "🔍 检查代码..."

# 检查后端
cd backend
golangci-lint run
cd ..

# 检查前端
cd frontend
npm run lint
cd ..

echo "✅ 检查完成！"
```

## 使用指南

### 脚本命名规范

- 使用小写字母和连字符
- 动词开头（如 `deploy-`, `build-`, `run-`）
- 描述性名称（如 `deploy-prod.sh` 而非 `deploy.sh`）
- Shell 脚本使用 `.sh` 扩展名
- Python 脚本使用 `.py` 扩展名

### 脚本编写规范

1. **Shebang**: 所有脚本必须以 shebang 开头
   ```bash
   #!/bin/bash
   ```

2. **错误处理**: 使用 `set -e` 在错误时退出
   ```bash
   set -e
   ```

3. **注释**: 添加清晰的注释说明
   ```bash
   # 这是一个注释
   ```

4. **日志输出**: 使用 emoji 和颜色增强可读性
   ```bash
   echo "🚀 开始部署..."
   echo "✅ 部署完成！"
   echo "❌ 部署失败！"
   ```

5. **参数验证**: 验证必需的参数
   ```bash
   if [ -z "$1" ]; then
       echo "❌ 缺少参数"
       exit 1
   fi
   ```

### 添加新脚本

1. 在对应目录下创建脚本文件
2. 添加 shebang 和错误处理
3. 编写脚本逻辑
4. 添加注释和文档
5. 设置可执行权限
   ```bash
   chmod +x scripts/new-script.sh
   ```
6. 更新本文档

## 最佳实践

1. **幂等性**: 脚本应该可以多次运行而不产生副作用
2. **可回滚**: 关键操作应该支持回滚
3. **日志记录**: 记录详细的操作日志
4. **错误处理**: 优雅地处理错误情况
5. **参数化**: 使用参数而非硬编码
6. **文档化**: 添加清晰的使用说明

## 常见问题

### Q: 如何调试脚本？
A: 使用 `bash -x script.sh` 查看详细执行过程

### Q: 如何传递参数？
A: 使用 `$1`, `$2` 等位置参数，或使用 `getopts` 解析选项

### Q: 如何处理密码等敏感信息？
A: 使用环境变量或配置文件，不要硬编码在脚本中

## 相关文档

- [部署指南](../docs/deployment.md)
- [开发指南](../docs/development.md)
- [CI/CD 配置](../.github/workflows/)

---

**维护者**: GAAS Platform Team
**最后更新**: 2026-01-24
**版本**: v1.0.0
