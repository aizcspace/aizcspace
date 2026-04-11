---
name: docker-push-to-registry
description: 推送 Docker 镜像到本地私有仓库 (https://registry.aizcspace.com)
trigger:
  - "推送镜像到仓库"
  - "docker push"
  - "push image"
  - "上传到registry"
---

# Docker 镜像推送到本地仓库

## 使用场景

当需要将本地构建的 Docker 镜像推送到 K8S 集群可访问的私有仓库 (https://registry.aizcspace.com) 时使用。

## 前置条件

1. Docker 镜像已构建完成
2. 镜像已打标签为 `https://registry.aizcspace.com/<repository>:<tag>`
3. 本地 registry 服务正常运行

## 快速使用

```bash
# 使用 Python 脚本推送
cd /home/anzhe/gaas-platform/frontend
python3 push_to_registry.py
```

## 手动步骤

### 1. 准备镜像

```bash
# 给镜像打标签
docker tag <source-image> https://registry.aizcspace.com/<repository>:<tag>

# 示例
docker tag harbor.aizcspace.com/aizc/frontend:latest https://registry.aizcspace.com/gaas/frontend:latest
```

### 2. 导出镜像

```bash
# 导出为 tar 文件
docker save https://registry.aizcspace.com/<repository>:<tag> > /tmp/image.tar

# 示例
docker save https://registry.aizcspace.com/gaas/frontend:latest > /tmp/frontend.tar
```

### 3. 使用脚本推送

```bash
# 运行推送脚本
python3 /home/anzhe/gaas-platform/frontend/push_to_registry.py
```

## 脚本说明

脚本位置: `/home/anzhe/gaas-platform/frontend/push_to_registry.py`

功能:
- 自动解析 Docker tar 文件
- 检查 layer 是否已存在（避免重复上传）
- 使用 Registry HTTP API 直接推送
- 支持大文件分块上传
- 自动验证推送结果

## 仓库地址

| 项目 | 仓库路径 |
|------|----------|
| Frontend | `gaas/frontend` |
| Gateway | `gaas/gateway` |
| Bifrost Gateway | `gaas/bifrost-gateway` |
| Miner Service | `gaas/miner-svc` |
| Token Service | `gaas/token-svc` |
| User Service | `gaas/user-svc` |
| Marketplace Service | `gaas/marketplace-svc` |
| Workflow Service | `gaas/workflow-svc` |

## 验证推送

```bash
# 查看仓库中的标签
curl -sk https://registry.aizcspace.com/v2/<repository>/tags/list

# 示例
curl -sk https://registry.aizcspace.com/v2/gaas/frontend/tags/list
```

## 更新 K8S 部署

```bash
# 更新镜像
kubectl set image deployment/<deployment-name> <container>=https://registry.aizcspace.com/<repository>:<tag> -n gaas-platform

# 重启部署
kubectl rollout restart deployment/<deployment-name> -n gaas-platform

# 查看状态
kubectl rollout status deployment/<deployment-name> -n gaas-platform
```

## 常见问题

### 1. Docker push 失败 (HTTPS 问题)

**现象**: `failed to do request: Head "https://registry.aizcspace.com/..."`

**解决**: 使用 Python 脚本直接调用 HTTP API，绕过 Docker daemon 的 HTTPS 强制。

### 2. ImagePullBackOff

**现象**: K8S Pod 无法拉取镜像

**检查**:
```bash
# 查看 Pod 事件
kubectl describe pod <pod-name> -n gaas-platform

# 确认镜像存在
curl -s http://10.54.0.2:5000/v2/<repository>/tags/list
```

### 3. 仓库路径错误

**现象**: `repository name not known to registry`

**解决**: 确认使用正确的仓库路径:
- ✅ `gaas/frontend`
- ❌ `aizc/frontend`

## 完整流程示例

```bash
# 1. 构建镜像
cd /home/anzhe/gaas-platform/frontend
docker build -t harbor.aizcspace.com/aizc/frontend:latest .

# 2. 导出镜像
docker save harbor.aizcspace.com/aizc/frontend:latest > /tmp/frontend.tar

# 3. 推送镜像
python3 push_to_registry.py

# 4. 更新 K8S
kubectl set image deployment/gaas-frontend frontend=https://registry.aizcspace.com/gaas/frontend:latest -n gaas-platform
kubectl rollout restart deployment/gaas-frontend -n gaas-platform
```

## 相关文件

- 推送脚本: `/home/anzhe/gaas-platform/frontend/push_to_registry.py`
- 辅助脚本: `/home/anzhe/gaas-platform/frontend/push_image.py`
