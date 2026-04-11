# FRPC - 内网穿透客户端

FRP 客户端，用于建立边缘主机与云平台之间的安全隧道。

## 参考项目

- **主要参考**: `../../references/frpc/`
- **辅助参考**: `../../references/frp/`

## 核心功能

- 安全隧道 (TLS 加密)
- 流量转发 (HTTP/HTTPS/TCP)
- 自动重连
- 心跳保活

## 目录结构

```
frpc/
├── config/              # 配置文件
│   └── frpc.ini
├── scripts/             # 启动脚本
│   ├── start.sh
│   └── health-check.sh
└── docs/                # 文档
    └── CONFIG.md
```

## 配置示例

```ini
[common]
server_addr = frps.gaas.ai
server_port = 7000
token = ${EDGE_HOST_TOKEN}
tls_enable = true

[cliproxyapi]
type = http
local_ip = 127.0.0.1
local_port = 8080
custom_domains = edge-${USER_ID}.gaas.ai
```

## 参考实现

参考 `references/frpc/` 的以下内容：
- `config/` - 配置文件结构
- `client/` - 客户端实现
- `protocol/` - 通信协议
