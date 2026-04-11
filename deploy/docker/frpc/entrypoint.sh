#!/bin/sh
# FRPC 入口脚本

set -e

# 如果提供了环境变量，生成配置文件
if [ -n "$FRP_SERVER_ADDR" ]; then
    cat > /etc/frp/frpc.ini <<EOF
[common]
server_addr = ${FRP_SERVER_ADDR}
server_port = ${FRP_SERVER_PORT:-7000}
token = ${FRP_TOKEN:-}

# 日志配置
log_file = /var/log/frpc.log
log_level = ${FRP_LOG_LEVEL:-info}
log_max_days = 3

# 连接池配置
tcp_mux = true
pool_count = 5

# 心跳配置
heartbeat_interval = 30
heartbeat_timeout = 90

# Web 管理界面（可选）
admin_addr = 0.0.0.0
admin_port = ${FRP_ADMIN_PORT:-7400}
admin_user = ${FRP_ADMIN_USER:-admin}
admin_pwd = ${FRP_ADMIN_PWD:-admin}
EOF

    # 添加代理配置
    if [ -n "$FRP_PROXY_NAME" ]; then
        cat >> /etc/frp/frpc.ini <<EOF

[${FRP_PROXY_NAME}]
type = ${FRP_PROXY_TYPE:-tcp}
local_ip = ${FRP_LOCAL_IP:-127.0.0.1}
local_port = ${FRP_LOCAL_PORT:-8080}
remote_port = ${FRP_REMOTE_PORT:-8080}
EOF

        # 如果类型是 http/https，添加自定义域名
        if [ "$FRP_PROXY_TYPE" = "http" ] || [ "$FRP_PROXY_TYPE" = "https" ]; then
            if [ -n "$FRP_CUSTOM_DOMAIN" ]; then
                echo "custom_domains = ${FRP_CUSTOM_DOMAIN}" >> /etc/frp/frpc.ini
            fi
        fi
    fi
fi

# 执行主命令
exec "$@"
