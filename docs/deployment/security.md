# GAAS Platform 安全指南

本文档介绍 GAAS Platform 的安全配置和最佳实践，包括网络安全、数据安全和访问控制。

## 目录

- [安全概述](#安全概述)
- [网络安全](#网络安全)
- [数据安全](#数据安全)
- [访问控制](#访问控制)
- [密钥管理](#密钥管理)
- [安全审计](#安全审计)
- [合规性](#合规性)

---

## 安全概述

### 安全架构

```
┌─────────────────────────────────────────────────────────────┐
│                        安全边界                              │
│  ┌───────────────────────────────────────────────────────┐ │
│  │                    WAF / CDN                           │ │
│  │              (DDoS 防护, 速率限制)                      │ │
│  └───────────────────────────────────────────────────────┘ │
│                            │                                │
│  ┌─────────────────────────▼─────────────────────────────┐ │
│  │                  Ingress Controller                    │ │
│  │              (TLS 终止, 路由规则)                       │ │
│  └─────────────────────────┬─────────────────────────────┘ │
│                            │                                │
│  ┌─────────────────────────▼─────────────────────────────┐ │
│  │                   API Gateway                          │ │
│  │         (认证, 授权, 速率限制, 审计)                     │ │
│  └─────────────────────────┬─────────────────────────────┘ │
│                            │                                │
│  ┌─────────────────────────▼─────────────────────────────┐ │
│  │              ┌─────────┐  ┌─────────┐                 │ │
│  │              │ Backend │  │ Frontend│                 │ │
│  │              │ Service │  │ Service │                 │ │
│  │              └────┬────┘  └────┬────┘                 │ │
│  │                   │          │                        │ │
│  │              ┌────┴──────────┴────┐                   │ │
│  │              │    Database        │                   │ │
│  │              │  (加密, 访问控制)   │                   │ │
│  │              └────────────────────┘                   │ │
│  └───────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────┘
```

### 安全原则

1. **最小权限原则**: 只授予必要的权限
2. **纵深防御**: 多层安全控制
3. **零信任**: 永不信任，始终验证
4. **安全默认**: 默认安全配置
5. **审计追踪**: 完整的操作日志

---

## 网络安全

### 1. TLS/SSL 配置

#### 证书管理

**使用 cert-manager:**
```yaml
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: letsencrypt-prod
spec:
  acme:
    server: https://acme-v02.api.letsencrypt.org/directory
    email: admin@gaas-platform.io
    privateKeySecretRef:
      name: letsencrypt-prod
    solvers:
      - http01:
          ingress:
            class: nginx
```

**Ingress TLS 配置:**
```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: gaas-ingress
  annotations:
    cert-manager.io/cluster-issuer: letsencrypt-prod
    nginx.ingress.kubernetes.io/ssl-redirect: "true"
    nginx.ingress.kubernetes.io/force-ssl-redirect: "true"
spec:
  tls:
    - hosts:
        - gaas.your-domain.com
      secretName: gaas-tls
  rules:
    - host: gaas.your-domain.com
      http:
        paths:
          - path: /
            pathType: Prefix
            backend:
              service:
                name: gaas-frontend
                port:
                  number: 80
```

#### 强 TLS 配置

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: gaas-ingress
  annotations:
    nginx.ingress.kubernetes.io/ssl-protocols: "TLSv1.2 TLSv1.3"
    nginx.ingress.kubernetes.io/ssl-ciphers: "ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384"
    nginx.ingress.kubernetes.io/ssl-prefer-server-ciphers: "true"
    nginx.ingress.kubernetes.io/hsts: "true"
    nginx.ingress.kubernetes.io/hsts-max-age: "31536000"
    nginx.ingress.kubernetes.io/hsts-include-subdomains: "true"
```

### 2. 网络策略

#### 零信任网络

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: default-deny-all
  namespace: gaas-platform
spec:
  podSelector: {}
  policyTypes:
    - Ingress
    - Egress
```

#### 服务间通信策略

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: gaas-backend-policy
  namespace: gaas-platform
spec:
  podSelector:
    matchLabels:
      app: gaas-backend
  policyTypes:
    - Ingress
    - Egress
  ingress:
    - from:
        - namespaceSelector:
            matchLabels:
              name: ingress-nginx
        - podSelector:
            matchLabels:
              app: gaas-frontend
      ports:
        - protocol: TCP
          port: 8080
  egress:
    - to:
        - podSelector:
            matchLabels:
              app: postgres
      ports:
        - protocol: TCP
          port: 5432
    - to:
        - podSelector:
            matchLabels:
              app: redis
      ports:
        - protocol: TCP
          port: 6379
```

### 3. DDoS 防护

#### 速率限制

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: gaas-ingress
  annotations:
    nginx.ingress.kubernetes.io/limit-rps: "10"
    nginx.ingress.kubernetes.io/limit-connections: "5"
    nginx.ingress.kubernetes.io/limit-rpm: "100"
```

#### WAF 配置

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: gaas-ingress
  annotations:
    nginx.ingress.kubernetes.io/enable-modsecurity: "true"
    nginx.ingress.kubernetes.io/enable-owasp-core-rules: "true"
    nginx.ingress.kubernetes.io/modsecurity-snippet: |
      SecRuleEngine On
      SecRequestBodyAccess On
      SecResponseBodyAccess On
```

---

## 数据安全

### 1. 数据库加密

#### 传输加密 (TLS)

```yaml
# PostgreSQL SSL 配置
database:
  url: postgresql://user:pass@host:5432/db?sslmode=require
  ssl:
    mode: require
    cert: /path/to/client-cert.pem
    key: /path/to/client-key.pem
    root_cert: /path/to/ca-cert.pem
```

#### 静态数据加密 (TDE)

```sql
-- PostgreSQL 透明数据加密 (使用 pgcrypto)
CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- 创建加密表
CREATE TABLE sensitive_data (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL,
    ssn BYTEA NOT NULL,  -- 加密存储
    created_at TIMESTAMP DEFAULT NOW()
);

-- 插入加密数据
INSERT INTO sensitive_data (user_id, ssn)
VALUES (1, pgp_sym_encrypt('123-45-6789', '${ENCRYPTION_KEY}'));

-- 查询解密数据
SELECT
    id,
    user_id,
    pgp_sym_decrypt(ssn, '${ENCRYPTION_KEY}') as ssn
FROM sensitive_data
WHERE user_id = 1;
```

### 2. 应用层加密

#### 敏感字段加密

```go
package crypto

import (
    "crypto/aes"
    "crypto/cipher"
    "crypto/rand"
    "encoding/base64"
    "io"
)

type Encrypter struct {
    key []byte
}

func NewEncrypter(key string) *Encrypter {
    return &Encrypter{
        key: []byte(key),
    }
}

func (e *Encrypter) Encrypt(plaintext string) (string, error) {
    block, err := aes.NewCipher(e.key)
    if err != nil {
        return "", err
    }

    gcm, err := cipher.NewGCM(block)
    if err != nil {
        return "", err
    }

    nonce := make([]byte, gcm.NonceSize())
    if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
        return "", err
    }

    ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
    return base64.StdEncoding.EncodeToString(ciphertext), nil
}

func (e *Encrypter) Decrypt(ciphertext string) (string, error) {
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
    nonce, ciphertextBytes := data[:nonceSize], data[nonceSize:]

    plaintext, err := gcm.Open(nil, nonce, ciphertextBytes, nil)
    if err != nil {
        return "", err
    }

    return string(plaintext), nil
}

// 使用示例
type User struct {
    ID       int    `json:"id"`
    Email    string `json:"email"`
    SSN      string `json:"-"` // 不序列化
    SSNEncrypted string `json:"ssn_encrypted"`
}

func (u *User) EncryptSSN(enc *crypto.Encrypter) error {
    encrypted, err := enc.Encrypt(u.SSN)
    if err != nil {
        return err
    }
    u.SSNEncrypted = encrypted
    u.SSN = "" // 清除明文
    return nil
}
```

### 3. 备份加密

```bash
#!/bin/bash
# backup-encrypt.sh

# 创建加密备份
pg_dump $DATABASE_URL | gzip | openssl enc -aes-256-cbc -salt -out backup.sql.gz.enc -k "$BACKUP_ENCRYPTION_KEY"

# 上传到安全存储
aws s3 cp backup.sql.gz.enc s3://gaas-backups/$(date +%Y%m%d)/backup.sql.gz.enc

# 验证备份
aws s3 ls s3://gaas-backups/$(date +%Y%m%d)/
```

---

## 访问控制

### 1. 认证机制

#### JWT 认证

```go
package auth

import (
    "time"
    "github.com/golang-jwt/jwt/v5"
)

type Claims struct {
    UserID    string `json:"user_id"`
    Email     string `json:"email"`
    Role      string `json:"role"`
    jwt.RegisteredClaims
}

func GenerateToken(userID, email, role string, secret []byte) (string, error) {
    claims := Claims{
        UserID: userID,
        Email:  email,
        Role:   role,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
            Issuer:    "gaas-platform",
        },
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(secret)
}

func ValidateToken(tokenString string, secret []byte) (*Claims, error) {
    token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
        if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
        }
        return secret, nil
    })

    if err != nil {
        return nil, err
    }

    if claims, ok := token.Claims.(*Claims); ok && token.Valid {
        return claims, nil
    }

    return nil, fmt.Errorf("invalid token")
}

// Gin 中间件
func JWTAuthMiddleware(secret []byte) gin.HandlerFunc {
    return func(c *gin.Context) {
        authHeader := c.GetHeader("Authorization")
        if authHeader == "" {
            c.AbortWithStatusJSON(401, gin.H{"error": "missing authorization header"})
            return
        }

        bearerToken := strings.Split(authHeader, " ")
        if len(bearerToken) != 2 || bearerToken[0] != "Bearer" {
            c.AbortWithStatusJSON(401, gin.H{"error": "invalid authorization header format"})
            return
        }

        claims, err := ValidateToken(bearerToken[1], secret)
        if err != nil {
            c.AbortWithStatusJSON(401, gin.H{"error": "invalid token"})
            return
        }

        c.Set("userID", claims.UserID)
        c.Set("email", claims.Email)
        c.Set("role", claims.Role)
        c.Next()
    }
}
```

#### API Key 认证

```go
type APIKey struct {
    ID        string    `json:"id"`
    Key       string    `json:"key"`
    UserID    string    `json:"user_id"`
    Name      string    `json:"name"`
    Scopes    []string  `json:"scopes"`
    ExpiresAt time.Time `json:"expires_at"`
    LastUsed  time.Time `json:"last_used"`
    RateLimit int       `json:"rate_limit"`
}

func GenerateAPIKey() (string, string) {
    // 生成前缀
    prefix := "gaas_"

    // 生成随机密钥
    key := make([]byte, 32)
    rand.Read(key)

    // 哈希存储
    hash := sha256.Sum256(key)

    return prefix + base64.URLEncoding.EncodeToString(key),
           base64.URLEncoding.EncodeToString(hash[:])
}

func APIKeyMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        apiKey := c.GetHeader("X-API-Key")
        if apiKey == "" {
            c.AbortWithStatusJSON(401, gin.H{"error": "missing API key"})
            return
        }

        // 验证 API Key
        key, err := validateAPIKey(apiKey)
        if err != nil {
            c.AbortWithStatusJSON(401, gin.H{"error": "invalid API key"})
            return
        }

        // 检查过期
        if time.Now().After(key.ExpiresAt) {
            c.AbortWithStatusJSON(401, gin.H{"error": "API key expired"})
            return
        }

        // 检查权限范围
        if !hasScope(key.Scopes, c.Request.URL.Path) {
            c.AbortWithStatusJSON(403, gin.H{"error": "insufficient scope"})
            return
        }

        // 速率限制检查
        if !checkRateLimit(key.ID, key.RateLimit) {
            c.AbortWithStatusJSON(429, gin.H{"error": "rate limit exceeded"})
            return
        }

        // 更新最后使用时间
        updateLastUsed(key.ID)

        c.Set("apiKeyID", key.ID)
        c.Set("userID", key.UserID)
        c.Next()
    }
}
```

### 2. 授权机制

#### RBAC (基于角色的访问控制)

```go
type Permission struct {
    Resource string `json:"resource"`
    Action   string `json:"action"`
}

type Role struct {
    ID          string       `json:"id"`
    Name        string       `json:"name"`
    Permissions []Permission `json:"permissions"`
}

var roles = map[string]Role{
    "admin": {
        ID:   "admin",
        Name: "Administrator",
        Permissions: []Permission{
            {Resource: "*", Action: "*"},
        },
    },
    "user": {
        ID:   "user",
        Name: "User",
        Permissions: []Permission{
            {Resource: "workbench", Action: "read"},
            {Resource: "workbench", Action: "write"},
            {Resource: "api", Action: "read"},
        },
    },
    "readonly": {
        ID:   "readonly",
        Name: "Read Only",
        Permissions: []Permission{
            {Resource: "workbench", Action: "read"},
            {Resource: "api", Action: "read"},
        },
    },
}

func CheckPermission(userRole, resource, action string) bool {
    role, exists := roles[userRole]
    if !exists {
        return false
    }

    for _, perm := range role.Permissions {
        if (perm.Resource == "*" || perm.Resource == resource) &&
           (perm.Action == "*" || perm.Action == action) {
            return true
        }
    }
    return false
}

// Gin 中间件
func RBACMiddleware(resource, action string) gin.HandlerFunc {
    return func(c *gin.Context) {
        role, exists := c.Get("role")
        if !exists {
            c.AbortWithStatusJSON(403, gin.H{"error": "role not found"})
            return
        }

        if !CheckPermission(role.(string), resource, action) {
            c.AbortWithStatusJSON(403, gin.H{"error": "permission denied"})
            return
        }

        c.Next()
    }
}

// 使用示例
router.GET("/api/v1/admin/users", JWTAuthMiddleware(secret), RBACMiddleware("users", "read"), getUsers)
router.POST("/api/v1/admin/users", JWTAuthMiddleware(secret), RBACMiddleware("users", "write"), createUser)
```

#### ABAC (基于属性的访问控制)

```go
type AccessContext struct {
    User      User      `json:"user"`
    Resource  Resource  `json:"resource"`
    Action    string    `json:"action"`
    Environment Environment `json:"environment"`
}

type Environment struct {
    Time      time.Time `json:"time"`
    IP        string    `json:"ip"`
    Location  string    `json:"location"`
}

func EvaluatePolicy(ctx AccessContext, policy Policy) (bool, error) {
    for _, rule := range policy.Rules {
        result, err := evaluateRule(ctx, rule)
        if err != nil {
            return false, err
        }
        if !result {
            return false, nil
        }
    }
    return true, nil
}

func evaluateRule(ctx AccessContext, rule Rule) (bool, error) {
    switch rule.Attribute {
    case "user.role":
        return ctx.User.Role == rule.Value, nil
    case "user.department":
        return ctx.User.Department == rule.Value, nil
    case "resource.owner":
        return ctx.Resource.OwnerID == ctx.User.ID, nil
    case "resource.classification":
        return ctx.Resource.Classification == rule.Value, nil
    case "environment.time":
        hour := ctx.Environment.Time.Hour()
        return hour >= 9 && hour <= 18, nil
    case "environment.ip":
        return isIPInRange(ctx.Environment.IP, rule.Value), nil
    default:
        return false, fmt.Errorf("unknown attribute: %s", rule.Attribute)
    }
}

// 使用示例
policy := Policy{
    Name: "Sensitive Data Access",
    Rules: []Rule{
        {Attribute: "user.role", Operator: "eq", Value: "manager"},
        {Attribute: "environment.time", Operator: "in_range", Value: "business_hours"},
        {Attribute: "environment.ip", Operator: "in", Value: "10.0.0.0/8"},
    },
}
```

### 3. 多因素认证 (MFA)

```go
package mfa

import (
    "github.com/pquerna/otp/totp"
    "github.com/skip2/go-qrcode"
)

type MFA struct {
    Secret string `json:"secret"`
    Enabled bool  `json:"enabled"`
}

func GenerateTOTPSecret(userID string) (*MFA, error) {
    key, err := totp.Generate(totp.GenerateOpts{
        Issuer:      "GAAS Platform",
        AccountName: userID,
    })
    if err != nil {
        return nil, err
    }

    return &MFA{
        Secret: key.Secret(),
        Enabled: false,
    }, nil
}

func GenerateQRCode(secret, userID string) ([]byte, error) {
    uri := fmt.Sprintf("otpauth://totp/GAAS:%s?secret=%s&issuer=GAAS%%20Platform", userID, secret)
    return qrcode.Encode(uri, qrcode.Medium, 256)
}

func VerifyTOTP(secret, code string) bool {
    return totp.Validate(code, secret)
}

func EnableMFA(userID string, code string) error {
    mfa, err := getMFAConfig(userID)
    if err != nil {
        return err
    }

    if !VerifyTOTP(mfa.Secret, code) {
        return fmt.Errorf("invalid TOTP code")
    }

    mfa.Enabled = true
    return saveMFAConfig(userID, mfa)
}

// Gin 中间件
func MFAMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        userID, _ := c.Get("userID")

        mfa, err := getMFAConfig(userID.(string))
        if err != nil || !mfa.Enabled {
            c.Next()
            return
        }

        mfaCode := c.GetHeader("X-MFA-Code")
        if mfaCode == "" {
            c.AbortWithStatusJSON(401, gin.H{"error": "MFA code required"})
            return
        }

        if !VerifyTOTP(mfa.Secret, mfaCode) {
            c.AbortWithStatusJSON(401, gin.H{"error": "invalid MFA code"})
            return
        }

        c.Next()
    }
}
```

---

## 密钥管理

### 1. 密钥轮换

```go
package keyrotation

type KeyManager struct {
    currentKey []byte
    previousKey []byte
    rotationTime time.Time
}

func NewKeyManager() *KeyManager {
    return &KeyManager{
        currentKey:   generateKey(),
        previousKey:  generateKey(),
        rotationTime: time.Now(),
    }
}

func (km *KeyManager) Rotate() {
    km.previousKey = km.currentKey
    km.currentKey = generateKey()
    km.rotationTime = time.Now()
}

func (km *KeyManager) GetCurrentKey() []byte {
    return km.currentKey
}

func (km *KeyManager) ValidateKey(key []byte) bool {
    return string(key) == string(km.currentKey) ||
           string(key) == string(km.previousKey)
}

func generateKey() []byte {
    key := make([]byte, 32)
    rand.Read(key)
    return key
}

// 自动轮换
func (km *KeyManager) StartAutoRotation(interval time.Duration) {
    ticker := time.NewTicker(interval)
    go func() {
        for range ticker.C {
            km.Rotate()
            log.Println("Keys rotated successfully")
        }
    }()
}
```

### 2. HSM 集成

```go
package hsm

import (
    "github.com/ThalesIgnite/crypto11"
)

type HSMClient struct {
    ctx *crypto11.Context
}

func NewHSMClient(config *crypto11.Config) (*HSMClient, error) {
    ctx, err := crypto11.Configure(config)
    if err != nil {
        return nil, err
    }
    return &HSMClient{ctx: ctx}, nil
}

func (h *HSMClient) GenerateKeyPair(label string) (crypto11.Signer, error) {
    return h.ctx.GenerateRSAKeyPair(label, nil, 2048)
}

func (h *HSMClient) Sign(data []byte, label string) ([]byte, error) {
    signer, err := h.ctx.FindKeyPair(nil, []byte(label))
    if err != nil {
        return nil, err
    }
    return signer.Sign(rand.Reader, data, crypto.SHA256)
}

func (h *HSMClient) Close() {
    h.ctx.Close()
}
```

---

## 安全审计

### 1. 审计日志

```go
package audit

type AuditEvent struct {
    ID          string    `json:"id"`
    Timestamp   time.Time `json:"timestamp"`
    UserID      string    `json:"user_id"`
    Action      string    `json:"action"`
    Resource    string    `json:"resource"`
    ResourceID  string    `json:"resource_id"`
    Status      string    `json:"status"`
    IP          string    `json:"ip"`
    UserAgent   string    `json:"user_agent"`
    Details     map[string]interface{} `json:"details"`
}

type AuditLogger struct {
    store AuditStore
}

func (al *AuditLogger) Log(event AuditEvent) error {
    event.ID = uuid.New().String()
    event.Timestamp = time.Now().UTC()

    // 异步写入
    go func() {
        if err := al.store.Save(event); err != nil {
            log.Printf("Failed to save audit log: %v", err)
        }
    }()

    return nil
}

// Gin 中间件
func AuditMiddleware(logger *AuditLogger) gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()

        c.Next()

        event := AuditEvent{
            UserID:     c.GetString("userID"),
            Action:     c.Request.Method,
            Resource:   c.FullPath(),
            Status:     fmt.Sprintf("%d", c.Writer.Status()),
            IP:         c.ClientIP(),
            UserAgent:  c.Request.UserAgent(),
            Details: map[string]interface{}{
                "duration": time.Since(start).Milliseconds(),
                "query":    c.Request.URL.Query(),
            },
        }

        logger.Log(event)
    }
}
```

### 2. 异常检测

```go
package security

type AnomalyDetector struct {
    baseline map[string]float64
    alerts   chan Alert
}

type Alert struct {
    Type        string    `json:"type"`
    Severity    string    `json:"severity"`
    Description string    `json:"description"`
    Timestamp   time.Time `json:"timestamp"`
}

func (ad *AnomalyDetector) Detect(event AuditEvent) {
    // 检测异常登录
    if event.Action == "login" && event.Status == "failed" {
        ad.checkBruteForce(event)
    }

    // 检测异常访问模式
    if event.Action == "access" {
        ad.checkAccessPattern(event)
    }

    // 检测数据泄露
    if strings.Contains(event.Action, "export") {
        ad.checkDataExfiltration(event)
    }
}

func (ad *AnomalyDetector) checkBruteForce(event AuditEvent) {
    key := fmt.Sprintf("login_failures:%s", event.IP)
    count := redis.Incr(key)
    redis.Expire(key, 1*time.Hour)

    if count > 10 {
        ad.alerts <- Alert{
            Type:        "brute_force",
            Severity:    "high",
            Description: fmt.Sprintf("Possible brute force attack from IP: %s", event.IP),
            Timestamp:   time.Now(),
        }
    }
}

func (ad *AnomalyDetector) checkAccessPattern(event AuditEvent) {
    // 检测非工作时间访问
    hour := event.Timestamp.Hour()
    if hour < 6 || hour > 22 {
        ad.alerts <- Alert{
            Type:        "off_hours_access",
            Severity:    "medium",
            Description: fmt.Sprintf("Off-hours access by user: %s", event.UserID),
            Timestamp:   time.Now(),
        }
    }

    // 检测地理位置异常
    // ...
}
```

---

## 合规性

### 1. GDPR 合规

```go
package gdpr

// 数据主体权利
type DataSubjectRights struct {
    db *sql.DB
}

// 访问权
func (dsr *DataSubjectRights) RightToAccess(userID string) (*UserData, error) {
    // 收集所有用户数据
    data := &UserData{}

    // 从各个表收集数据
    err := dsr.db.QueryRow("SELECT * FROM users WHERE id = $1", userID).Scan(&data.Profile)
    if err != nil {
        return nil, err
    }

    // 收集活动日志
    rows, err := dsr.db.Query("SELECT * FROM audit_logs WHERE user_id = $1", userID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    // ...

    return data, nil
}

// 删除权 (被遗忘权)
func (dsr *DataSubjectRights) RightToErasure(userID string) error {
    tx, err := dsr.db.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()

    // 删除或匿名化用户数据
    _, err = tx.Exec("UPDATE users SET email = NULL, name = 'Deleted User' WHERE id = $1", userID)
    if err != nil {
        return err
    }

    // 删除敏感数据
    _, err = tx.Exec("DELETE FROM sensitive_data WHERE user_id = $1", userID)
    if err != nil {
        return err
    }

    // 保留审计日志但匿名化
    _, err = tx.Exec("UPDATE audit_logs SET user_id = 'ANONYMIZED' WHERE user_id = $1", userID)
    if err != nil {
        return err
    }

    return tx.Commit()
}

// 数据可携带权
func (dsr *DataSubjectRights) RightToDataPortability(userID string) ([]byte, error) {
    data, err := dsr.RightToAccess(userID)
    if err != nil {
        return nil, err
    }

    // 导出为机器可读格式 (JSON)
    return json.MarshalIndent(data, "", "  ")
}
```

### 2. SOC 2 合规

```yaml
# 控制措施映射
controls:
  cc6.1:
    description: "逻辑访问安全"
    implementations:
      - rbac_system
      - mfa_authentication
      - api_key_management

  cc6.2:
    description: "访问移除"
    implementations:
      - automated_deprovisioning
      - access_review_process

  cc6.3:
    description: "访问授权"
    implementations:
      - approval_workflows
      - least_privilege

  cc6.6:
    description: "加密"
    implementations:
      - tls_encryption
      - database_encryption
      - backup_encryption

  cc7.2:
    description: "系统监控"
    implementations:
      - audit_logging
      - anomaly_detection
      - siem_integration
```

---

**文档版本**: v1.0.0
**最后更新**: 2024-01-15
**维护者**: GAAS Platform Team
