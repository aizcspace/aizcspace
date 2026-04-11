# GAAS Platform 配置说明

本文档详细说明 GAAS Platform 的所有配置选项，包括环境变量、配置文件和密钥管理。

## 目录

- [环境变量](#环境变量)
- [配置文件](#配置文件)
- [密钥管理](#密钥管理)
- [配置热重载](#配置热重载)
- [多环境配置](#多环境配置)
- [配置验证](#配置验证)

---

## 环境变量

### 全局配置

| 变量名 | 说明 | 默认值 | 必需 |
|--------|------|--------|------|
| `GAAS_ENV` | 运行环境 | `development` | 是 |
| `GAAS_VERSION` | 应用版本 | `latest` | 否 |
| `GAAS_DOMAIN` | 主域名 | `localhost` | 生产环境必需 |
| `LOG_LEVEL` | 日志级别 | `info` | 否 |
| `LOG_FORMAT` | 日志格式 | `json` | 否 |

**环境值选项:**
- `development` - 开发环境
- `staging` - 预发布环境
- `production` - 生产环境

**日志级别选项:**
- `debug` - 调试信息
- `info` - 一般信息
- `warn` - 警告信息
- `error` - 错误信息

### 后端服务配置

#### 服务器配置

| 变量名 | 说明 | 默认值 | 必需 |
|--------|------|--------|------|
| `SERVER_PORT` | HTTP 服务端口 | `8080` | 否 |
| `SERVER_GRPC_PORT` | gRPC 服务端口 | `9090` | 否 |
| `SERVER_MODE` | 运行模式 | `development` | 否 |
| `SERVER_TIMEOUT` | 请求超时(秒) | `30` | 否 |
| `SERVER_MAX_BODY_SIZE` | 最大请求体大小(MB) | `50` | 否 |

#### 数据库配置

| 变量名 | 说明 | 默认值 | 必需 |
|--------|------|--------|------|
| `DATABASE_URL` | PostgreSQL 连接字符串 | - | 是 |
| `DATABASE_MAX_CONNECTIONS` | 最大连接数 | `20` | 否 |
| `DATABASE_MAX_IDLE_CONNECTIONS` | 最大空闲连接数 | `5` | 否 |
| `DATABASE_CONN_MAX_LIFETIME` | 连接最大生命周期(分钟) | `30` | 否 |

**连接字符串格式:**
```
postgresql://[user]:[password]@[host]:[port]/[dbname]?sslmode=[mode]
```

**示例:**
```bash
# 无 SSL
DATABASE_URL=postgresql://postgres:password@localhost:5432/gaas?sslmode=disable

# 使用 SSL
DATABASE_URL=postgresql://postgres:password@localhost:5432/gaas?sslmode=require

# 带连接参数
DATABASE_URL=postgresql://postgres:password@localhost:5432/gaas?sslmode=require&connect_timeout=10&application_name=gaas
```

#### Redis 配置

| 变量名 | 说明 | 默认值 | 必需 |
|--------|------|--------|------|
| `REDIS_URL` | Redis 连接字符串 | - | 是 |
| `REDIS_POOL_SIZE` | 连接池大小 | `10` | 否 |
| `REDIS_MIN_IDLE_CONNECTIONS` | 最小空闲连接数 | `3` | 否 |
| `REDIS_MAX_RETRIES` | 最大重试次数 | `3` | 否 |

**连接字符串格式:**
```
redis://[password@][host]:[port]/[db]
rediss://[password@][host]:[port]/[db]  # SSL
```

**示例:**
```bash
# 无密码
REDIS_URL=redis://localhost:6379/0

# 带密码
REDIS_URL=redis://:password@localhost:6379/0

# SSL 连接
REDIS_URL=rediss://:password@localhost:6379/0
```

#### JWT 配置

| 变量名 | 说明 | 默认值 | 必需 |
|--------|------|--------|------|
| `JWT_SECRET` | JWT 签名密钥 | - | 是 |
| `JWT_EXPIRATION` | Token 过期时间(小时) | `24` | 否 |
| `JWT_REFRESH_EXPIRATION` | 刷新 Token 过期时间(天) | `7` | 否 |
| `JWT_ISSUER` | Token 签发者 | `gaas-platform` | 否 |

**生成安全的 JWT Secret:**
```bash
# 生成 256 位随机密钥
openssl rand -base64 32

# 或使用 pwgen
pwgen -s 64 1
```

#### 存储配置

| 变量名 | 说明 | 默认值 | 必需 |
|--------|------|--------|------|
| `STORAGE_TYPE` | 存储类型 | `minio` | 否 |
| `MINIO_ENDPOINT` | MinIO 服务端点 | - | 是 |
| `MINIO_ACCESS_KEY` | MinIO Access Key | - | 是 |
| `MINIO_SECRET_KEY` | MinIO Secret Key | - | 是 |
| `MINIO_BUCKET` | 默认 Bucket 名称 | `gaas` | 否 |
| `MINIO_REGION` | MinIO 区域 | `us-east-1` | 否 |
| `MINIO_USE_SSL` | 是否使用 SSL | `false` | 否 |

**S3 兼容配置:**
```bash
# AWS S3
STORAGE_TYPE=s3
S3_ENDPOINT=s3.amazonaws.com
S3_ACCESS_KEY=AKIA...
S3_SECRET_KEY=...
S3_BUCKET=gaas-bucket
S3_REGION=us-west-2

# 阿里云 OSS
STORAGE_TYPE=oss
OSS_ENDPOINT=oss-cn-hangzhou.aliyuncs.com
OSS_ACCESS_KEY=...
OSS_SECRET_KEY=...
OSS_BUCKET=gaas-bucket
```

### 消息队列配置

#### NATS 配置

| 变量名 | 说明 | 默认值 | 必需 |
|--------|------|--------|------|
| `NATS_URL` | NATS 连接地址 | `nats://localhost:4222` | 否 |
| `NATS_MAX_RECONNECTS` | 最大重连次数 | `10` | 否 |
| `NATS_RECONNECT_WAIT` | 重连等待时间(秒) | `1` | 否 |

### AI 服务配置

#### OpenAI 配置

| 变量名 | 说明 | 默认值 | 必需 |
|--------|------|--------|------|
| `OPENAI_API_KEY` | OpenAI API Key | - | 否 |
| `OPENAI_BASE_URL` | OpenAI 基础 URL | `https://api.openai.com/v1` | 否 |
| `OPENAI_DEFAULT_MODEL` | 默认模型 | `gpt-4` | 否 |
| `OPENAI_TIMEOUT` | 请求超时(秒) | `60` | 否 |

#### Anthropic 配置

| 变量名 | 说明 | 默认值 | 必需 |
|--------|------|--------|------|
| `ANTHROPIC_API_KEY` | Anthropic API Key | - | 否 |
| `ANTHROPIC_DEFAULT_MODEL` | 默认模型 | `claude-3-opus-20240229` | 否 |

#### Bifrost Gateway 配置

| 变量名 | 说明 | 默认值 | 必需 |
|--------|------|--------|------|
| `BIFROST_PORT` | HTTP 服务端口 | `7080` | 否 |
| `BIFROST_UI_PORT` | UI 服务端口 | `7081` | 否 |
| `BIFROST_METRICS_PORT` | 监控端口 | `7090` | 否 |
| `BIFROST_RATE_LIMIT_RPM` | 每分钟请求限制 | `60` | 否 |
| `BIFROST_RATE_LIMIT_BURST` | 突发请求限制 | `10` | 否 |

### 区块链配置

#### Aptos 配置

| 变量名 | 说明 | 默认值 | 必需 |
|--------|------|--------|------|
| `APTOS_NODE_URL` | Aptos 节点 URL | - | 否 |
| `APTOS_PRIVATE_KEY` | 私钥 | - | 交易必需 |
| `APTOS_NETWORK` | 网络类型 | `mainnet` | 否 |
| `APTOS_CONTRACT_ADDRESS` | 合约地址 | - | 否 |

**网络类型:**
- `mainnet` - 主网
- `testnet` - 测试网
- `devnet` - 开发网

**示例:**
```bash
# 主网
APTOS_NODE_URL=https://fullnode.mainnet.aptoslabs.com
APTOS_NETWORK=mainnet

# 测试网
APTOS_NODE_URL=https://fullnode.testnet.aptoslabs.com
APTOS_NETWORK=testnet
```

### 前端配置

| 变量名 | 说明 | 默认值 | 必需 |
|--------|------|--------|------|
| `VITE_API_URL` | API 基础 URL | `http://localhost:8080` | 否 |
| `VITE_WS_URL` | WebSocket URL | `ws://localhost:8080` | 否 |
| `VITE_BIFROST_URL` | Bifrost Gateway URL | `http://localhost:7080` | 否 |
| `VITE_KEYCLOAK_URL` | Keycloak URL | `http://localhost:7082` | 否 |
| `VITE_KEYCLOAK_REALM` | Keycloak Realm | `gaas` | 否 |
| `VITE_KEYCLOAK_CLIENT_ID` | Keycloak Client ID | `gaas-frontend` | 否 |

### Keycloak 配置

| 变量名 | 说明 | 默认值 | 必需 |
|--------|------|--------|------|
| `KEYCLOAK_URL` | Keycloak 服务 URL | - | 否 |
| `KEYCLOAK_REALM` | Realm 名称 | `gaas` | 否 |
| `KEYCLOAK_CLIENT_ID` | Client ID | `gaas-backend` | 否 |
| `KEYCLOAK_CLIENT_SECRET` | Client Secret | - | 否 |
| `KEYCLOAK_ADMIN_USERNAME` | 管理员用户名 | - | 否 |
| `KEYCLOAK_ADMIN_PASSWORD` | 管理员密码 | - | 否 |

---

## 配置文件

### 1. Bifrost 配置文件

**文件路径:** `deploy/bifrost/config/bifrost.yaml`

```yaml
# Bifrost AI Gateway - 主配置文件

# 服务器配置
server:
  port: 7080
  ui_port: 7081
  host: 0.0.0.0
  read_timeout: 30s
  write_timeout: 30s
  idle_timeout: 120s

# 日志配置
logging:
  level: info
  format: json
  output: stdout
  file_path: /app/logs/bifrost.log
  max_size: 100
  max_backups: 5
  max_age: 30

# 数据库配置
database:
  type: postgres
  postgres:
    host: host.docker.internal
    port: 5432
    user: bifrost
    password: "${DB_PASSWORD}"
    database: bifrost
    ssl_mode: disable
    max_connections: 20
    max_idle_connections: 5

# 缓存配置
cache:
  enabled: true
  type: redis
  ttl: 3600
  max_size: 1000
  redis:
    host: host.docker.internal
    port: 6379
    password: "${REDIS_PASSWORD}"
    db: 1

# 语义缓存配置
semantic_cache:
  enabled: true
  similarity_threshold: 0.95
  embedding_model: text-embedding-3-small
  max_entries: 10000
  ttl: 86400

# MCP (Model Context Protocol) 网关配置
mcp:
  enabled: true
  port: 8082
  servers:
    - name: gaas-tools
      command: node
      args: ["/app/mcp/gaas-tools.js"]
      enabled: true

# 速率限制配置
rate_limit:
  enabled: true
  requests_per_minute: 60
  requests_per_hour: 1000
  burst_size: 10

# 配额管理
quota:
  enabled: true
  default_monthly_limit: 1000000
  warning_threshold: 0.8

# 虚拟密钥配置
virtual_keys:
  enabled: true
  encryption_key: "${VIRTUAL_KEY_ENCRYPTION_KEY}"

# 监控配置
metrics:
  enabled: true
  port: 7090
  path: /metrics
  prometheus:
    enabled: true
  health_check:
    enabled: true
    path: /health

# 链路追踪
tracing:
  enabled: false
  type: jaeger
  jaeger:
    endpoint: http://localhost:14268/api/traces

# Webhook 配置
webhooks:
  enabled: true
  events:
    - request.started
    - request.completed
    - request.failed
    - quota.exceeded
  endpoints:
    - url: http://host.docker.internal:8051/api/v1/bifrost/webhook
      secret: "${WEBHOOK_SECRET}"
      events: ["*"]

# 安全配置
security:
  cors:
    enabled: true
    allowed_origins:
      - "http://localhost:3000"
      - "https://*.your-domain.com"
    allowed_methods:
      - GET
      - POST
      - PUT
      - DELETE
      - OPTIONS
    allowed_headers:
      - "*"
    allow_credentials: true
    max_age: 86400

# 功能开关
features:
  streaming: true
  batch_requests: true
  multimodal: true
  function_calling: true
  json_mode: true
  seed: true
```

### 2. 后端配置文件

**文件路径:** `backend/config/config.yaml`

```yaml
# GAAS Platform Backend 配置

app:
  name: GAAS Platform
  version: ${GAAS_VERSION}
  environment: ${GAAS_ENV}

server:
  port: 8080
  grpc_port: 9090
  mode: ${SERVER_MODE}
  timeout: 30s
  max_body_size: 50MB
  cors:
    enabled: true
    origins:
      - "http://localhost:3000"
      - "https://*.your-domain.com"

database:
  driver: postgres
  source: ${DATABASE_URL}
  max_open_conns: 20
  max_idle_conns: 5
  conn_max_lifetime: 30m

redis:
  addr: ${REDIS_URL}
  pool_size: 10
  min_idle_conns: 3
  max_retries: 3

jwt:
  secret: ${JWT_SECRET}
  expiration: 24h
  refresh_expiration: 7d
  issuer: gaas-platform

storage:
  type: ${STORAGE_TYPE}
  minio:
    endpoint: ${MINIO_ENDPOINT}
    access_key: ${MINIO_ACCESS_KEY}
    secret_key: ${MINIO_SECRET_KEY}
    bucket: ${MINIO_BUCKET}
    region: ${MINIO_REGION}
    use_ssl: ${MINIO_USE_SSL}

nats:
  url: ${NATS_URL}
  max_reconnects: 10
  reconnect_wait: 1s

ai:
  providers:
    openai:
      api_key: ${OPENAI_API_KEY}
      base_url: ${OPENAI_BASE_URL}
      default_model: ${OPENAI_DEFAULT_MODEL}
      timeout: 60s
    anthropic:
      api_key: ${ANTHROPIC_API_KEY}
      default_model: ${ANTHROPIC_DEFAULT_MODEL}

blockchain:
  aptos:
    node_url: ${APTOS_NODE_URL}
    private_key: ${APTOS_PRIVATE_KEY}
    network: ${APTOS_NETWORK}
    contract_address: ${APTOS_CONTRACT_ADDRESS}

keycloak:
  url: ${KEYCLOAK_URL}
  realm: ${KEYCLOAK_REALM}
  client_id: ${KEYCLOAK_CLIENT_ID}
  client_secret: ${KEYCLOAK_CLIENT_SECRET}

logging:
  level: ${LOG_LEVEL}
  format: ${LOG_FORMAT}
  output: stdout
```

### 3. 前端配置文件

**文件路径:** `frontend/.env.production`

```env
# 生产环境配置

# API 配置
VITE_API_URL=https://api.your-domain.com
VITE_WS_URL=wss://api.your-domain.com

# Bifrost Gateway 配置
VITE_BIFROST_URL=https://bifrost.your-domain.com

# Keycloak 配置
VITE_KEYCLOAK_URL=https://auth.your-domain.com
VITE_KEYCLOAK_REALM=gaas
VITE_KEYCLOAK_CLIENT_ID=gaas-frontend

# Aptos 配置
VITE_APTOS_NETWORK=mainnet
VITE_APTOS_NODE_URL=https://fullnode.mainnet.aptoslabs.com

# 功能开关
VITE_ENABLE_ANALYTICS=true
VITE_ENABLE_SENTRY=true
VITE_SENTRY_DSN=https://xxx@xxx.ingest.sentry.io/xxx
```

---

## 密钥管理

### 1. Docker Secrets

**创建 Secret:**
```bash
# 从文件创建
echo "your-secret-value" | docker secret create gaas_jwt_secret -

# 从 stdin 创建
cat jwt-secret.txt | docker secret create gaas_jwt_secret -

# 使用 openssl 生成并创建
openssl rand -base64 32 | docker secret create gaas_jwt_secret -
```

**在 Docker Compose 中使用:**
```yaml
version: '3.8'

services:
  backend:
    image: gaas-platform/backend:latest
    secrets:
      - source: gaas_jwt_secret
        target: /run/secrets/jwt_secret
        mode: 0400
    environment:
      - JWT_SECRET_FILE=/run/secrets/jwt_secret

secrets:
  gaas_jwt_secret:
    external: true
```

### 2. Kubernetes Secrets

**创建 Secret:**
```bash
# 从命令行创建
kubectl create secret generic gaas-jwt-secret \
  --from-literal=secret="your-secret-value" \
  --namespace=gaas-platform

# 从文件创建
kubectl create secret generic gaas-api-keys \
  --from-file=openai=openai-key.txt \
  --from-file=anthropic=anthropic-key.txt \
  --namespace=gaas-platform

# 从环境变量文件创建
kubectl create secret generic gaas-config \
  --from-env-file=secrets.env \
  --namespace=gaas-platform
```

**在 Pod 中使用:**
```yaml
apiVersion: v1
kind: Pod
metadata:
  name: gaas-backend
spec:
  containers:
    - name: backend
      image: gaas-platform/backend:latest
      env:
        - name: JWT_SECRET
          valueFrom:
            secretKeyRef:
              name: gaas-jwt-secret
              key: secret
      volumeMounts:
        - name: api-keys
          mountPath: /etc/gaas/keys
          readOnly: true
  volumes:
    - name: api-keys
      secret:
        secretName: gaas-api-keys
```

### 3. HashiCorp Vault

**安装 Vault:**
```bash
# 使用 Helm 安装
helm repo add hashicorp https://helm.releases.hashicorp.com
helm install vault hashicorp/vault \
  --set "server.dev.enabled=true" \
  --namespace vault \
  --create-namespace
```

**配置 Vault:**
```bash
# 启用 KV 引擎
vault secrets enable -path=secret kv-v2

# 写入密钥
vault kv put secret/gaas/jwt secret="your-jwt-secret"
vault kv put secret/gaas/database url="postgresql://..."

# 读取密钥
vault kv get secret/gaas/jwt
```

**在应用中使用:**
```go
import "github.com/hashicorp/vault/api"

func loadVaultSecrets() (*api.Secret, error) {
    config := api.DefaultConfig()
    config.Address = "http://vault:8200"

    client, err := api.NewClient(config)
    if err != nil {
        return nil, err
    }

    client.SetToken("your-vault-token")

    secret, err := client.Logical().Read("secret/data/gaas/jwt")
    if err != nil {
        return nil, err
    }

    return secret, nil
}
```

### 4. AWS Secrets Manager

**创建 Secret:**
```bash
aws secretsmanager create-secret \
  --name gaas/production/jwt-secret \
  --secret-string '{"secret":"your-jwt-secret"}'

aws secretsmanager create-secret \
  --name gaas/production/database-url \
  --secret-string 'postgresql://...'
```

**在应用中使用:**
```go
import (
    "github.com/aws/aws-sdk-go/aws"
    "github.com/aws/aws-sdk-go/aws/session"
    "github.com/aws/aws-sdk-go/service/secretsmanager"
)

func getAWSSecret(secretName string) (string, error) {
    sess, err := session.NewSession(&aws.Config{
        Region: aws.String("us-west-2"),
    })
    if err != nil {
        return "", err
    }

    svc := secretsmanager.New(sess)
    input := &secretsmanager.GetSecretValueInput{
        SecretId: aws.String(secretName),
    }

    result, err := svc.GetSecretValue(input)
    if err != nil {
        return "", err
    }

    return *result.SecretString, nil
}
```

### 5. Azure Key Vault

**创建 Secret:**
```bash
az keyvault secret set \
  --vault-name gaas-keyvault \
  --name jwt-secret \
  --value "your-jwt-secret"
```

**在应用中使用:**
```go
import (
    "github.com/Azure/azure-sdk-for-go/sdk/azidentity"
    "github.com/Azure/azure-sdk-for-go/sdk/keyvault/azsecrets"
)

func getAzureSecret(vaultURL, secretName string) (string, error) {
    cred, err := azidentity.NewDefaultAzureCredential(nil)
    if err != nil {
        return "", err
    }

    client, err := azsecrets.NewClient(vaultURL, cred, nil)
    if err != nil {
        return "", err
    }

    resp, err := client.GetSecret(context.TODO(), secretName, "", nil)
    if err != nil {
        return "", err
    }

    return *resp.Value, nil
}
```

---

## 配置热重载

### 实现热重载

**Go 示例:**
```go
package config

import (
    "sync"
    "time"
    "github.com/fsnotify/fsnotify"
)

type Config struct {
    mu     sync.RWMutex
    values map[string]interface{}
    path   string
}

func NewConfig(path string) (*Config, error) {
    c := &Config{
        path:   path,
        values: make(map[string]interface{}),
    }

    if err := c.load(); err != nil {
        return nil, err
    }

    go c.watch()

    return c, nil
}

func (c *Config) load() error {
    // 加载配置文件
    return nil
}

func (c *Config) watch() {
    watcher, err := fsnotify.NewWatcher()
    if err != nil {
        log.Fatal(err)
    }
    defer watcher.Close()

    if err := watcher.Add(c.path); err != nil {
        log.Fatal(err)
    }

    for {
        select {
        case event, ok := <-watcher.Events:
            if !ok {
                return
            }
            if event.Op&fsnotify.Write == fsnotify.Write {
                log.Println("Config file modified:", event.Name)
                if err := c.load(); err != nil {
                    log.Printf("Failed to reload config: %v", err)
                }
            }
        case err, ok := <-watcher.Errors:
            if !ok {
                return
            }
            log.Printf("Watcher error: %v", err)
        }
    }
}

func (c *Config) Get(key string) interface{} {
    c.mu.RLock()
    defer c.mu.RUnlock()
    return c.values[key]
}
```

**Node.js 示例:**
```javascript
const fs = require('fs');
const path = require('path');
const yaml = require('js-yaml');

class Config {
    constructor(configPath) {
        this.configPath = configPath;
        this.config = this.load();
        this.watch();
    }

    load() {
        const content = fs.readFileSync(this.configPath, 'utf8');
        return yaml.load(content);
    }

    watch() {
        fs.watchFile(this.configPath, { interval: 1000 }, () => {
            console.log('Config file modified, reloading...');
            try {
                this.config = this.load();
                console.log('Config reloaded successfully');
            } catch (error) {
                console.error('Failed to reload config:', error);
            }
        });
    }

    get(key) {
        return this.config[key];
    }
}

module.exports = Config;
```

---

## 多环境配置

### 配置结构

```
config/
├── default.yaml          # 默认配置
├── development.yaml      # 开发环境
├── staging.yaml          # 预发布环境
├── production.yaml       # 生产环境
└── local.yaml            # 本地配置 (gitignore)
```

### 配置合并策略

```go
package config

import (
    "github.com/spf13/viper"
)

func LoadConfig(env string) (*viper.Viper, error) {
    v := viper.New()

    // 设置默认配置
    v.SetConfigName("default")
    v.SetConfigType("yaml")
    v.AddConfigPath("./config")

    if err := v.ReadInConfig(); err != nil {
        return nil, err
    }

    // 加载环境特定配置
    if env != "" {
        v.SetConfigName(env)
        if err := v.MergeInConfig(); err != nil {
            return nil, err
        }
    }

    // 从环境变量读取
    v.AutomaticEnv()
    v.SetEnvPrefix("GAAS")

    return v, nil
}
```

### 环境特定配置示例

**development.yaml:**
```yaml
server:
  port: 8080
  mode: development

database:
  max_open_conns: 5
  max_idle_conns: 2

logging:
  level: debug
  format: text

features:
  enable_swagger: true
  enable_profiling: true
```

**production.yaml:**
```yaml
server:
  port: 8080
  mode: production
  timeout: 30s

database:
  max_open_conns: 20
  max_idle_conns: 5

logging:
  level: info
  format: json

features:
  enable_swagger: false
  enable_profiling: false

security:
  rate_limit:
    enabled: true
    requests_per_minute: 100
```

---

## 配置验证

### JSON Schema 验证

**schema.json:**
```json
{
  "$schema": "http://json-schema.org/draft-07/schema#",
  "type": "object",
  "required": ["server", "database"],
  "properties": {
    "server": {
      "type": "object",
      "required": ["port"],
      "properties": {
        "port": {
          "type": "integer",
          "minimum": 1,
          "maximum": 65535
        },
        "mode": {
          "type": "string",
          "enum": ["development", "staging", "production"]
        }
      }
    },
    "database": {
      "type": "object",
      "required": ["url"],
      "properties": {
        "url": {
          "type": "string",
          "format": "uri"
        },
        "max_open_conns": {
          "type": "integer",
          "minimum": 1,
          "maximum": 100
        }
      }
    }
  }
}
```

**Go 验证:**
```go
import (
    "github.com/xeipuuv/gojsonschema"
)

func ValidateConfig(config []byte, schema []byte) error {
    schemaLoader := gojsonschema.NewBytesLoader(schema)
    documentLoader := gojsonschema.NewBytesLoader(config)

    result, err := gojsonschema.Validate(schemaLoader, documentLoader)
    if err != nil {
        return err
    }

    if !result.Valid() {
        var errors []string
        for _, err := range result.Errors() {
            errors = append(errors, err.String())
        }
        return fmt.Errorf("config validation failed: %v", errors)
    }

    return nil
}
```

### 启动时验证

```go
func main() {
    // 加载配置
    cfg, err := config.Load()
    if err != nil {
        log.Fatalf("Failed to load config: %v", err)
    }

    // 验证必需配置
    if err := validateConfig(cfg); err != nil {
        log.Fatalf("Config validation failed: %v", err)
    }

    // 启动应用
    app := NewApp(cfg)
    app.Run()
}

func validateConfig(cfg *config.Config) error {
    // 验证数据库连接
    if cfg.Database.URL == "" {
        return fmt.Errorf("database url is required")
    }

    // 验证 JWT 密钥长度
    if len(cfg.JWT.Secret) < 32 {
        return fmt.Errorf("jwt secret must be at least 32 characters")
    }

    // 验证端口范围
    if cfg.Server.Port < 1 || cfg.Server.Port > 65535 {
        return fmt.Errorf("server port must be between 1 and 65535")
    }

    return nil
}
```

---

**文档版本**: v1.0.0
**最后更新**: 2024-01-15
**维护者**: GAAS Platform Team
