# Config 配置管理模块

## 📋 参考项目

本模块参考以下开源项目实现：

### 主要参考
- **Viper**: `../../references/viper/`
  - 核心文件: `viper/viper.go` - 配置管理核心
  - 核心文件: `viper/util.go` - 工具函数
  - 核心文件: `viper/watch.go` - 配置监听
  - 用途: 配置加载、环境变量、配置热更新

- **Consul**: `../../references/consul/`
  - 核心文件: `consul/api/kv.go` - KV 存储
  - 核心文件: `consul/watch/` - 配置监听
  - 核心文件: `consul/agent/config/` - 配置管理
  - 用途: 分布式配置中心、配置同步、服务发现

- **etcd**: `../../references/etcd/`
  - 核心文件: `etcd/clientv3/config.go` - 客户端配置
  - 核心文件: `etcd/clientv3/watch.go` - 配置监听
  - 用途: 分布式配置存储、配置监听

### 辅助参考
- **go-validator**: `../../references/validator/`
  - 核心文件: `validator/validator.go` - 配置验证
  - 用途: 结构体验证、字段校验

- **envconfig**: `../../references/envconfig/`
  - 核心文件: `envconfig/envconfig.go` - 环境变量解析
  - 用途: 环境变量到结构体映射

- **Vault**: `../../references/vault/`
  - 核心文件: `vault/api/secret.go` - 密钥管理
  - 用途: 敏感配置加密存储

### 架构对比

**Viper 架构**:
```
Viper:
├── Config Sources (配置源)
│   ├── Config Files (配置文件)
│   ├── Environment Variables (环境变量)
│   ├── Remote Config (远程配置)
│   ├── Command Line Flags (命令行参数)
│   └── Defaults (默认值)
├── File Formats (文件格式)
│   ├── YAML
│   ├── JSON
│   ├── TOML
│   ├── HCL
│   └── Properties
├── Watch (监听)
│   ├── File Watch (文件监听)
│   ├── Remote Watch (远程监听)
│   └── Callbacks (回调)
└── Access (访问)
    ├── Get/Set (获取/设置)
    ├── Unmarshal (反序列化)
    └── Type Conversion (类型转换)
```

**Consul 架构**:
```
Consul:
├── KV Store (键值存储)
│   ├── Hierarchical Keys (层级键)
│   ├── Transactions (事务)
│   ├── Watch (监听)
│   └── ACL (访问控制)
├── Service Discovery (服务发现)
│   ├── Service Registration (服务注册)
│   ├── Health Checks (健康检查)
│   └── DNS Interface (DNS 接口)
├── Configuration (配置)
│   ├── Centralized Config (中心化配置)
│   ├── Config Sync (配置同步)
│   └── Config Templates (配置模板)
└── Security (安全)
    ├── ACL (访问控制列表)
    ├── Encryption (加密)
    └── Intentions (意图)
```

**GAAS Config 适配**:
```
GAAS Config:
├── Loading - 参考 Viper
│   ├── YAML 配置文件
│   ├── 环境变量覆盖
│   ├── 多环境配置（dev/prod）
│   ├── 配置合并策略
│   └── 默认值设置
├── Validation - 参考 go-validator
│   ├── 结构体标签验证
│   ├── 自定义验证规则
│   ├── 依赖关系检查
│   └── 启动时验证
├── Encryption - 参考 Vault
│   ├── AES-256-GCM 加密
│   ├── 敏感字段自动解密
│   ├── 密钥轮换支持
│   └── 加密前缀标识
├── Hot Reload - 参考 Viper + Consul
│   ├── 文件变更监听
│   ├── 配置变更回调
│   ├── 优雅重载
│   └── 回滚机制
└── Remote Config - 扩展
    ├── Consul KV 集成（可选）
    ├── etcd 集成（可选）
    ├── 配置版本管理
    └── 配置审计日志
```

### 代码示例

参考 `viper/viper.go:100-200`:
```go
// 配置加载器（参考 Viper）
type Loader struct {
    viper     *viper.Viper
    validator *validator.Validate
    encryptor *Encryptor
}

// 创建加载器（参考 Viper New）
func NewLoader() *Loader {
    v := viper.New()

    // 1. 设置默认值（参考 Viper SetDefault）
    v.SetDefault("server.port", 8080)
    v.SetDefault("server.mode", "development")
    v.SetDefault("database.max_open_conns", 100)
    v.SetDefault("database.max_idle_conns", 10)
    v.SetDefault("redis.pool_size", 100)

    // 2. 设置环境变量（参考 Viper AutomaticEnv）
    v.SetEnvPrefix("GAAS")
    v.AutomaticEnv()
    v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

    return &Loader{
        viper:     v,
        validator: validator.New(),
        encryptor: NewEncryptor(),
    }
}

// 加载配置（参考 Viper ReadInConfig）
func (l *Loader) Load(configPath string) (*Config, error) {
    // 1. 设置配置文件（参考 Viper SetConfigFile）
    l.viper.SetConfigFile(configPath)
    l.viper.SetConfigType("yaml")

    // 2. 读取配置文件（参考 Viper ReadInConfig）
    if err := l.viper.ReadInConfig(); err != nil {
        if _, ok := err.(viper.ConfigFileNotFoundError); ok {
            slog.Warn("config file not found, using defaults and env vars")
        } else {
            return nil, fmt.Errorf("failed to read config: %w", err)
        }
    }

    // 3. 解析配置（参考 Viper Unmarshal）
    var config Config
    if err := l.viper.Unmarshal(&config); err != nil {
        return nil, fmt.Errorf("failed to unmarshal config: %w", err)
    }

    // 4. 解密敏感配置（扩展）
    if err := l.decryptSecrets(&config); err != nil {
        return nil, fmt.Errorf("failed to decrypt secrets: %w", err)
    }

    // 5. 验证配置（参考 go-validator）
    if err := l.validator.Struct(&config); err != nil {
        return nil, fmt.Errorf("invalid config: %w", err)
    }

    slog.Info("config loaded successfully",
        "file", configPath,
        "mode", config.Server.Mode,
    )

    return &config, nil
}

// 解密敏感配置（参考 Vault Secret Decryption）
func (l *Loader) decryptSecrets(config *Config) error {
    // 使用反射遍历所有字段
    v := reflect.ValueOf(config).Elem()
    return l.decryptStruct(v)
}

func (l *Loader) decryptStruct(v reflect.Value) error {
    for i := 0; i < v.NumField(); i++ {
        field := v.Field(i)

        switch field.Kind() {
        case reflect.String:
            // 检查是否是加密字段
            if str := field.String(); strings.HasPrefix(str, "encrypted:") {
                decrypted, err := l.encryptor.Decrypt(strings.TrimPrefix(str, "encrypted:"))
                if err != nil {
                    return fmt.Errorf("failed to decrypt field %s: %w", v.Type().Field(i).Name, err)
                }
                field.SetString(decrypted)
            }

        case reflect.Struct:
            // 递归处理嵌套结构体
            if err := l.decryptStruct(field); err != nil {
                return err
            }
        }
    }

    return nil
}
```

参考 `viper/watch.go:50-150`:
```go
// 配置监听器（参考 Viper WatchConfig）
type Watcher struct {
    viper    *viper.Viper
    handlers map[string][]ChangeHandler
    mu       sync.RWMutex
}

// 变更处理器
type ChangeHandler func(old, new interface{}) error

// 创建监听器
func NewWatcher(v *viper.Viper) *Watcher {
    return &Watcher{
        viper:    v,
        handlers: make(map[string][]ChangeHandler),
    }
}

// 监听配置变更（参考 Viper WatchConfig）
func (w *Watcher) Watch(ctx context.Context) error {
    // 1. 启动文件监听（参考 Viper WatchConfig）
    w.viper.WatchConfig()

    // 2. 注册变更回调（参考 Viper OnConfigChange）
    w.viper.OnConfigChange(func(e fsnotify.Event) {
        slog.Info("config file changed",
            "file", e.Name,
            "op", e.Op.String(),
        )

        // 重新加载配置
        var newConfig Config
        if err := w.viper.Unmarshal(&newConfig); err != nil {
            slog.Error("failed to unmarshal config after change", "error", err)
            return
        }

        // 触发变更处理器
        w.notifyHandlers(&newConfig)
    })

    // 3. 等待上下文取消
    <-ctx.Done()
    return nil
}

// 通知处理器
func (w *Watcher) notifyHandlers(newConfig *Config) {
    w.mu.RLock()
    defer w.mu.RUnlock()

    // 获取旧配置
    var oldConfig Config
    w.viper.Unmarshal(&oldConfig)

    // 比较并触发变更
    if oldConfig.Database != newConfig.Database {
        w.triggerHandlers("Database", oldConfig.Database, newConfig.Database)
    }

    if oldConfig.Redis != newConfig.Redis {
        w.triggerHandlers("Redis", oldConfig.Redis, newConfig.Redis)
    }

    if oldConfig.Feature != newConfig.Feature {
        w.triggerHandlers("Feature", oldConfig.Feature, newConfig.Feature)
    }
}

// 触发处理器
func (w *Watcher) triggerHandlers(key string, old, new interface{}) {
    handlers, ok := w.handlers[key]
    if !ok {
        return
    }

    for _, handler := range handlers {
        if err := handler(old, new); err != nil {
            slog.Error("config change handler failed",
                "key", key,
                "error", err,
            )
        }
    }
}

// 注册变更处理器
func (w *Watcher) OnChange(key string, handler ChangeHandler) {
    w.mu.Lock()
    defer w.mu.Unlock()

    w.handlers[key] = append(w.handlers[key], handler)
}
```

参考 `vault/api/secret.go:100-200`:
```go
// 配置加密器（参考 Vault Encryption）
type Encryptor struct {
    key []byte
}

// 创建加密器
func NewEncryptor() *Encryptor {
    // 从环境变量读取加密密钥
    keyStr := os.Getenv("GAAS_ENCRYPTION_KEY")
    if keyStr == "" {
        // 生成默认密钥（仅用于开发环境）
        keyStr = "default-encryption-key-32bytes"
    }

    // 确保密钥长度为 32 字节（AES-256）
    key := []byte(keyStr)
    if len(key) < 32 {
        key = append(key, make([]byte, 32-len(key))...)
    } else if len(key) > 32 {
        key = key[:32]
    }

    return &Encryptor{key: key}
}

// 加密（参考 Vault Transit Encrypt）
func (e *Encryptor) Encrypt(plaintext string) (string, error) {
    // 1. 创建 AES cipher（参考 Vault AES-256-GCM）
    block, err := aes.NewCipher(e.key)
    if err != nil {
        return "", err
    }

    // 2. 创建 GCM mode
    gcm, err := cipher.NewGCM(block)
    if err != nil {
        return "", err
    }

    // 3. 生成随机 nonce
    nonce := make([]byte, gcm.NonceSize())
    if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
        return "", err
    }

    // 4. 加密
    ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)

    // 5. Base64 编码
    return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// 解密（参考 Vault Transit Decrypt）
func (e *Encryptor) Decrypt(ciphertext string) (string, error) {
    // 1. Base64 解码
    data, err := base64.StdEncoding.DecodeString(ciphertext)
    if err != nil {
        return "", err
    }

    // 2. 创建 AES cipher
    block, err := aes.NewCipher(e.key)
    if err != nil {
        return "", err
    }

    // 3. 创建 GCM mode
    gcm, err := cipher.NewGCM(block)
    if err != nil {
        return "", err
    }

    // 4. 提取 nonce
    nonceSize := gcm.NonceSize()
    if len(data) < nonceSize {
        return "", errors.New("ciphertext too short")
    }

    nonce, ciphertext := data[:nonceSize], data[nonceSize:]

    // 5. 解密
    plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
    if err != nil {
        return "", err
    }

    return string(plaintext), nil
}
```

### 核心创新

**相比 Viper 和 Consul 的扩展**:
1. **自动解密**: 支持 `encrypted:` 前缀的敏感配置自动解密
2. **结构化验证**: 使用 validator 标签进行启动时配置验证
3. **多环境管理**: 支持 dev/staging/prod 多环境配置文件
4. **配置加密工具**: 提供 CLI 工具加密敏感配置
5. **热更新回调**: 支持配置变更时的自定义处理逻辑
6. **配置审计**: 记录所有配置变更历史
7. **远程配置集成**: 可选集成 Consul/etcd 作为配置中心

## 模块职责

Config 模块负责：
1. 应用配置加载和管理
2. 环境变量处理
3. 配置热更新
4. 配置验证
5. 多环境配置管理
6. 敏感配置加密

## 目录结构

```
config/
├── loader.go         # 配置加载器
├── validator.go      # 配置验证
├── watcher.go        # 配置监听
├── encryptor.go      # 配置加密
├── env.go            # 环境变量
└── types.go          # 配置类型定义
```

## 配置结构

```go
// 应用配置
type Config struct {
    Server      ServerConfig      `mapstructure:"server" validate:"required"`
    Database    DatabaseConfig    `mapstructure:"database" validate:"required"`
    Redis       RedisConfig       `mapstructure:"redis" validate:"required"`
    MinIO       MinIOConfig       `mapstructure:"minio" validate:"required"`
    NATS        NATSConfig        `mapstructure:"nats" validate:"required"`
    Auth        AuthConfig        `mapstructure:"auth" validate:"required"`
    LiteLLM     LiteLLMConfig     `mapstructure:"litellm" validate:"required"`
    Kubernetes  KubernetesConfig  `mapstructure:"kubernetes"`
    Monitoring  MonitoringConfig  `mapstructure:"monitoring"`
    Feature     FeatureConfig     `mapstructure:"feature"`
}

// 服务器配置
type ServerConfig struct {
    Host         string        `mapstructure:"host" validate:"required"`
    Port         int           `mapstructure:"port" validate:"required,min=1,max=65535"`
    Mode         string        `mapstructure:"mode" validate:"required,oneof=development production"`
    ReadTimeout  time.Duration `mapstructure:"read_timeout"`
    WriteTimeout time.Duration `mapstructure:"write_timeout"`
    MaxBodySize  int64         `mapstructure:"max_body_size"`
}

// 数据库配置
type DatabaseConfig struct {
    Host            string        `mapstructure:"host" validate:"required"`
    Port            int           `mapstructure:"port" validate:"required"`
    User            string        `mapstructure:"user" validate:"required"`
    Password        string        `mapstructure:"password" validate:"required"`
    Database        string        `mapstructure:"database" validate:"required"`
    SSLMode         string        `mapstructure:"ssl_mode"`
    MaxOpenConns    int           `mapstructure:"max_open_conns"`
    MaxIdleConns    int           `mapstructure:"max_idle_conns"`
    ConnMaxLifetime time.Duration `mapstructure:"conn_max_lifetime"`
}

// Redis 配置
type RedisConfig struct {
    Host         string        `mapstructure:"host" validate:"required"`
    Port         int           `mapstructure:"port" validate:"required"`
    Password     string        `mapstructure:"password"`
    DB           int           `mapstructure:"db"`
    PoolSize     int           `mapstructure:"pool_size"`
    MinIdleConns int           `mapstructure:"min_idle_conns"`
    DialTimeout  time.Duration `mapstructure:"dial_timeout"`
}

// MinIO 配置
type MinIOConfig struct {
    Endpoint  string `mapstructure:"endpoint" validate:"required"`
    AccessKey string `mapstructure:"access_key" validate:"required"`
    SecretKey string `mapstructure:"secret_key" validate:"required"`
    UseSSL    bool   `mapstructure:"use_ssl"`
    Bucket    string `mapstructure:"bucket" validate:"required"`
}

// NATS 配置
type NATSConfig struct {
    URL         string        `mapstructure:"url" validate:"required"`
    ClusterID   string        `mapstructure:"cluster_id"`
    MaxReconnect int          `mapstructure:"max_reconnect"`
    ReconnectWait time.Duration `mapstructure:"reconnect_wait"`
}

// 认证配置
type AuthConfig struct {
    JWT      JWTConfig      `mapstructure:"jwt" validate:"required"`
    OAuth    OAuthConfig    `mapstructure:"oauth"`
    Session  SessionConfig  `mapstructure:"session"`
}

type JWTConfig struct {
    Secret     string        `mapstructure:"secret" validate:"required,min=32"`
    Expire     time.Duration `mapstructure:"expire" validate:"required"`
    RefreshExpire time.Duration `mapstructure:"refresh_expire"`
}

type OAuthConfig struct {
    Providers map[string]OAuthProvider `mapstructure:"providers"`
}

type OAuthProvider struct {
    ClientID     string   `mapstructure:"client_id" validate:"required"`
    ClientSecret string   `mapstructure:"client_secret" validate:"required"`
    RedirectURL  string   `mapstructure:"redirect_url" validate:"required,url"`
    Scopes       []string `mapstructure:"scopes"`
}

// LiteLLM 配置
type LiteLLMConfig struct {
    URL     string `mapstructure:"url" validate:"required,url"`
    APIKey  string `mapstructure:"api_key"`
    Timeout time.Duration `mapstructure:"timeout"`
}

// Kubernetes 配置
type KubernetesConfig struct {
    Kubeconfig string `mapstructure:"kubeconfig"`
    Namespace  string `mapstructure:"namespace" validate:"required"`
    InCluster  bool   `mapstructure:"in_cluster"`
}

// 监控配置
type MonitoringConfig struct {
    Prometheus PrometheusConfig `mapstructure:"prometheus"`
    Jaeger     JaegerConfig     `mapstructure:"jaeger"`
    Sentry     SentryConfig     `mapstructure:"sentry"`
}

type PrometheusConfig struct {
    Enabled bool   `mapstructure:"enabled"`
    Port    int    `mapstructure:"port"`
    Path    string `mapstructure:"path"`
}

type JaegerConfig struct {
    Enabled     bool   `mapstructure:"enabled"`
    Endpoint    string `mapstructure:"endpoint"`
    ServiceName string `mapstructure:"service_name"`
}

type SentryConfig struct {
    Enabled bool   `mapstructure:"enabled"`
    DSN     string `mapstructure:"dsn"`
}

// 功能开关配置
type FeatureConfig struct {
    EnableWorkflow   bool `mapstructure:"enable_workflow"`
    EnableInvestment bool `mapstructure:"enable_investment"`
    EnableTalent     bool `mapstructure:"enable_talent"`
    EnableAIZC       bool `mapstructure:"enable_aizc"`
}
```

## 配置加载

```go
// 配置加载器
type Loader struct {
    viper     *viper.Viper
    validator *validator.Validate
    encryptor *Encryptor
}

// 加载配置
func (l *Loader) Load(configPath string) (*Config, error) {
    // 1. 设置配置文件
    l.viper.SetConfigFile(configPath)
    l.viper.SetConfigType("yaml")

    // 2. 设置环境变量
    l.viper.SetEnvPrefix("GAAS")
    l.viper.AutomaticEnv()
    l.viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

    // 3. 读取配置文件
    if err := l.viper.ReadInConfig(); err != nil {
        return nil, fmt.Errorf("failed to read config: %w", err)
    }

    // 4. 解析配置
    var config Config
    if err := l.viper.Unmarshal(&config); err != nil {
        return nil, fmt.Errorf("failed to unmarshal config: %w", err)
    }

    // 5. 解密敏感配置
    if err := l.decryptSecrets(&config); err != nil {
        return nil, fmt.Errorf("failed to decrypt secrets: %w", err)
    }

    // 6. 验证配置
    if err := l.validator.Struct(&config); err != nil {
        return nil, fmt.Errorf("invalid config: %w", err)
    }

    return &config, nil
}

// 解密敏感配置
func (l *Loader) decryptSecrets(config *Config) error {
    // 解密数据库密码
    if strings.HasPrefix(config.Database.Password, "encrypted:") {
        decrypted, err := l.encryptor.Decrypt(strings.TrimPrefix(config.Database.Password, "encrypted:"))
        if err != nil {
            return err
        }
        config.Database.Password = decrypted
    }

    // 解密 Redis 密码
    if strings.HasPrefix(config.Redis.Password, "encrypted:") {
        decrypted, err := l.encryptor.Decrypt(strings.TrimPrefix(config.Redis.Password, "encrypted:"))
        if err != nil {
            return err
        }
        config.Redis.Password = decrypted
    }

    // 解密 MinIO 密钥
    if strings.HasPrefix(config.MinIO.SecretKey, "encrypted:") {
        decrypted, err := l.encryptor.Decrypt(strings.TrimPrefix(config.MinIO.SecretKey, "encrypted:"))
        if err != nil {
            return err
        }
        config.MinIO.SecretKey = decrypted
    }

    // 解密 JWT Secret
    if strings.HasPrefix(config.Auth.JWT.Secret, "encrypted:") {
        decrypted, err := l.encryptor.Decrypt(strings.TrimPrefix(config.Auth.JWT.Secret, "encrypted:"))
        if err != nil {
            return err
        }
        config.Auth.JWT.Secret = decrypted
    }

    return nil
}
```

## 配置热更新

```go
// 配置监听器
type Watcher struct {
    viper    *viper.Viper
    handlers map[string][]ChangeHandler
    mu       sync.RWMutex
}

// 变更处理器
type ChangeHandler func(old, new interface{}) error

// 监听配置变更
func (w *Watcher) Watch(ctx context.Context) error {
    w.viper.WatchConfig()

    w.viper.OnConfigChange(func(e fsnotify.Event) {
        slog.Info("config file changed", "file", e.Name)

        // 重新加载配置
        var newConfig Config
        if err := w.viper.Unmarshal(&newConfig); err != nil {
            slog.Error("failed to unmarshal config", "error", err)
            return
        }

        // 触发变更处理器
        w.mu.RLock()
        defer w.mu.RUnlock()

        for key, handlers := range w.handlers {
            oldVal := w.viper.Get(key)
            newVal := reflect.ValueOf(&newConfig).Elem().FieldByName(key).Interface()

            if !reflect.DeepEqual(oldVal, newVal) {
                for _, handler := range handlers {
                    if err := handler(oldVal, newVal); err != nil {
                        slog.Error("config change handler failed",
                            "key", key,
                            "error", err,
                        )
                    }
                }
            }
        }
    })

    <-ctx.Done()
    return nil
}

// 注册变更处理器
func (w *Watcher) OnChange(key string, handler ChangeHandler) {
    w.mu.Lock()
    defer w.mu.Unlock()

    if w.handlers == nil {
        w.handlers = make(map[string][]ChangeHandler)
    }

    w.handlers[key] = append(w.handlers[key], handler)
}
```

## 配置加密

```go
// 配置加密器
type Encryptor struct {
    key []byte
}

// 加密
func (e *Encryptor) Encrypt(plaintext string) (string, error) {
    block, err := aes.NewCipher(e.key)
    if err != nil {
        return "", err
    }

    gcm, err := cipher.NewGCM(block)
    if err != nil {
        return "", err
    }

    nonce := make([]byte, gcm.NonceSize())
    if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
        return "", err
    }

    ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
    return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// 解密
func (e *Encryptor) Decrypt(ciphertext string) (string, error) {
    data, err := base64.StdEncoding.DecodeString(ciphertext)
    if err != nil {
        return "", err
    }

    block, err := aes.NewCipher(e.key)
    if err != nil {
        return "", err
    }

    gcm, err := cipher.NewGCM(block)
    if err != nil {
        return "", err
    }

    nonceSize := gcm.NonceSize()
    if len(data) < nonceSize {
        return "", errors.New("ciphertext too short")
    }

    nonce, ciphertext := data[:nonceSize], data[nonceSize:]
    plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
    if err != nil {
        return "", err
    }

    return string(plaintext), nil
}
```

## 配置文件示例

```yaml
# config/config.yaml

server:
  host: 0.0.0.0
  port: 8080
  mode: development
  read_timeout: 30s
  write_timeout: 30s
  max_body_size: 10485760  # 10MB

database:
  host: localhost
  port: 5432
  user: gaas
  password: encrypted:xxxxx  # 加密后的密码
  database: gaas
  ssl_mode: disable
  max_open_conns: 100
  max_idle_conns: 10
  conn_max_lifetime: 1h

redis:
  host: localhost
  port: 6379
  password: encrypted:xxxxx
  db: 0
  pool_size: 100
  min_idle_conns: 10
  dial_timeout: 5s

minio:
  endpoint: localhost:9000
  access_key: minioadmin
  secret_key: encrypted:xxxxx
  use_ssl: false
  bucket: gaas

nats:
  url: nats://localhost:4222
  cluster_id: gaas-cluster
  max_reconnect: 10
  reconnect_wait: 2s

auth:
  jwt:
    secret: encrypted:xxxxx
    expire: 24h
    refresh_expire: 168h  # 7 days
  oauth:
    providers:
      github:
        client_id: xxxxx
        client_secret: encrypted:xxxxx
        redirect_url: http://localhost:8080/auth/github/callback
        scopes:
          - user:email
      google:
        client_id: xxxxx
        client_secret: encrypted:xxxxx
        redirect_url: http://localhost:8080/auth/google/callback
        scopes:
          - email
          - profile

litellm:
  url: http://localhost:4000
  api_key: sk-xxxxx
  timeout: 60s

kubernetes:
  namespace: gaas
  in_cluster: false
  kubeconfig: ~/.kube/config

monitoring:
  prometheus:
    enabled: true
    port: 9090
    path: /metrics
  jaeger:
    enabled: true
    endpoint: http://localhost:14268/api/traces
    service_name: gaas-backend
  sentry:
    enabled: false
    dsn: https://xxxxx@sentry.io/xxxxx

feature:
  enable_workflow: true
  enable_investment: true
  enable_talent: true
  enable_aizc: true
```

## 环境变量覆盖

```bash
# 环境变量会自动覆盖配置文件
# 格式: GAAS_<section>_<key>

export GAAS_SERVER_PORT=9090
export GAAS_DATABASE_HOST=postgres.example.com
export GAAS_DATABASE_PASSWORD=secret123
export GAAS_REDIS_HOST=redis.example.com
export GAAS_AUTH_JWT_SECRET=my-secret-key
```

## 使用示例

```go
package main

import (
    "context"
    "log"

    "gaas-platform/backend/internal/config"
)

func main() {
    // 1. 加载配置
    loader := config.NewLoader()
    cfg, err := loader.Load("config/config.yaml")
    if err != nil {
        log.Fatal(err)
    }

    // 2. 启动配置监听
    watcher := config.NewWatcher(loader.Viper())

    // 注册变更处理器
    watcher.OnChange("Database", func(old, new interface{}) error {
        log.Println("database config changed, reconnecting...")
        // 重新连接数据库
        return nil
    })

    go watcher.Watch(context.Background())

    // 3. 使用配置
    log.Printf("Server starting on %s:%d", cfg.Server.Host, cfg.Server.Port)
}
```

## 开发要点

1. **配置安全**
   - 敏感配置加密
   - 不提交明文密码
   - 使用环境变量
   - 权限控制

2. **配置验证**
   - 启动时验证
   - 类型检查
   - 范围检查
   - 依赖检查

3. **配置管理**
   - 多环境支持
   - 配置版本控制
   - 配置文档
   - 默认值设置

4. **热更新**
   - 监听文件变更
   - 优雅重载
   - 回滚机制
   - 变更通知
