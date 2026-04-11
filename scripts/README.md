# GAAS Platform 脚本集合

本目录包含GAAS Platform项目的常用开发和运维脚本。

## 脚本列表

### 🚀 部署相关

| 脚本 | 用途 | 使用示例 |
|------|------|----------|
| `build-and-push.sh` | 完整部署工作流 | `./build-and-push.sh [镜像名] [版本号]` |
| `k8s-rollback.sh` | K8S快速回滚 | `./k8s-rollback.sh [版本号]` |
| `logs.sh` | 查看应用日志 | `./logs.sh [-f]` |
| `status.sh` | 查看系统状态 | `./status.sh` |

### 🧪 测试相关

| 脚本 | 用途 | 使用示例 |
|------|------|----------|
| `test-console.sh` | 控制台自动化测试 | `./test-console.sh` |
| `test-admin.sh` | 管理员后台测试 | `./test-admin.sh` |

### 🐳 Docker相关

| 脚本 | 用途 | 使用示例 |
|------|------|----------|
| `docker-cleanup.sh` | 清理Docker资源 | `./docker-cleanup.sh` |

## 快速开始

### 1. 部署新版本

```bash
# 完整部署流程
./build-and-push.sh

# 指定版本
./build-and-push.sh gaas-backend v1.2.3
```

### 2. 查看状态

```bash
# 查看所有资源状态
./status.sh

# 查看日志
./logs.sh

# 实时跟踪日志
./logs.sh -f
```

### 3. 运行测试

```bash
# 测试用户控制台
./test-console.sh

# 测试管理员后台
./test-admin.sh
```

### 4. 回滚操作

```bash
# 回滚到上一个版本
./k8s-rollback.sh

# 回滚到指定版本
./k8s-rollback.sh 3
```

## 环境变量

所有脚本都支持以下环境变量：

```bash
export NAMESPACE=gaas              # K8S命名空间
export DEPLOYMENT=gaas-backend     # Deployment名称
export REGISTRY=registry.aizcspace.com  # 镜像仓库
export REPO=gaas                   # 仓库名
```

## 快捷命令

在Claude Code中使用：

```bash
/deploy          # 构建并推送镜像
/test-console    # 测试控制台
/test-admin      # 测试管理员后台
/k8s-status      # 查看K8S状态
/k8s-logs        # 查看日志
/k8s-restart     # 重启服务
```

## 注意事项

1. 所有脚本需要在项目根目录执行
2. 需要预先配置好 kubectl 和 docker
3. 需要有 registry.aizcspace.com 的登录权限
4. 测试脚本需要 Node.js 环境
