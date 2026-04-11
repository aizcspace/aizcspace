# CLIProxyAPI - AI API 路由网关

AI CLI 统一管理和智能路由网关，支持多种 AI CLI 的认证、代理和计费。

## 参考项目

- **主要参考**: `../../references/CLIProxyAPI/`
- **辅助参考**: `../../references/cliproxyapi-management/`

## 核心功能

- 多 CLI 登录管理 (Claude Code, ChatGPT, Gemini, Copilot)
- API Key 本地加密存储 (AES-256-GCM)
- 智能路由和负载均衡
- 使用统计和计费

## 目录结构

```
cliproxyapi/
├── cmd/                   # 入口文件
│   └── main.go
├── internal/              # 内部包
│   ├── router/           # 路由管理
│   ├── auth/             # CLI 认证
│   ├── proxy/            # API 代理
│   ├── billing/          # 计费统计
│   └── crypto/           # 加密解密
├── config/               # 配置文件
│   └── config.yaml
└── docs/                 # 文档
    └── API.md
```

## 技术栈

- Go 1.23
- Gin (HTTP 框架)
- AES-256-GCM (加密)
- OAuth2 (认证)

## 参考实现

参考 `references/CLIProxyAPI/` 的以下模块：
- `internal/router/` - 路由管理
- `internal/auth/` - OAuth2 认证
- `internal/proxy/` - API 代理
- `config/` - 配置管理
