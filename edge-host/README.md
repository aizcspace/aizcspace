# GAAS Edge Host - 用户 AI 边缘主机

用户本地 MAX MINI 主机上的边缘计算系统，提供隐私保护的 AI 服务和算力共享能力。

## 快速开始

```bash
# 1. 克隆项目
git clone https://github.com/your-org/gaas-platform.git
cd gaas-platform/edge-host

# 2. 配置环境变量
cp .env.example .env
# 编辑 .env 文件

# 3. 启动服务
docker-compose up -d

# 4. 验证部署
./scripts/health-check.sh
```

## 核心组件

- **CLIProxyAPI** - AI API 路由网关
- **OpenClaw** - AI 代理框架
- **FRPC** - 内网穿透客户端

## 文档

- [架构设计](docs/ARCHITECTURE.md)
- [部署指南](docs/DEPLOYMENT.md)
- [API 文档](docs/API.md)
- [Claude 配置](.claude/CLAUDE.md)

## 参考项目

- [CLIProxyAPI](../references/CLIProxyAPI/)
- [OpenClaw](../references/openclaw/)
- [FRPC](../references/frpc/)
