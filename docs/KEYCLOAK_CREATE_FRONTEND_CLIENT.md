# Keycloak 创建 gaas-frontend 客户端指南

## 问题确认

当前 Keycloak 中缺少 `gaas-frontend` 客户端，这是前端 OAuth 登录必需的。

## 创建步骤

### 1. 登录 Keycloak Admin Console

访问: `https://auth.aizcspace.com/admin`
使用: `admin / admin123`

### 2. 创建 gaas-frontend 客户端

1. 点击左侧菜单 **Clients**
2. 点击右上角 **Create client** 按钮
3. 填写 General settings:

| 字段 | 值 |
|------|-----|
| **Client ID** | `gaas-frontend` |
| **Name** | `GAAS Frontend` |
| **Description** | `GAAS Platform Web Frontend` |

4. 点击 **Next**

### 3. 配置 Capability config

| 字段 | 值 |
|------|-----|
| **Client authentication** | `OFF` (公开客户端) |
| **Authorization** | `OFF` |
| **Standard flow** | `✅ ON` |
| **Direct access grants** | `OFF` |
| **Implicit flow** | `OFF` |

5. 点击 **Next**

### 4. 配置 Login settings

| 字段 | 值 |
|------|-----|
| **Root URL** | `https://www.aizcspace.com` |
| **Home URL** | `https://www.aizcspace.com` |
| **Valid redirect URIs** | `https://www.aizcspace.com/*` |
| **Valid post logout redirect URIs** | `https://www.aizcspace.com/*` |
| **Web origins** | `https://www.aizcspace.com` |

6. 点击 **Save**

---

## 完整配置截图参考

### General settings
```
Client ID: gaas-frontend
Name: GAAS Frontend
Description: GAAS Platform Web Frontend
Always display in UI: OFF
```

### Access settings
```
Root URL: https://www.aizcspace.com
Home URL: https://www.aizcspace.com
Valid redirect URIs: https://www.aizcspace.com/*
Valid post logout redirect URIs: https://www.aizcspace.com/*
Web origins: https://www.aizcspace.com
```

### Capability config
```
Client authentication: OFF (这是关键！前端是公开客户端)
Authorization: OFF
Standard flow: ON ✅
Direct access grants: OFF
Implicit flow: OFF
```

---

## 重要说明

### 为什么 Client authentication 必须是 OFF？

因为 `gaas-frontend` 是**公开客户端 (Public Client)**：
- 前端代码运行在浏览器中，无法安全存储 client_secret
- 任何用户都可以查看前端代码，所以不能把 secret 放在前端
- 这是 OAuth 2.0 / OIDC 的标准做法

对比 `gaas-backend`：
- `gaas-backend` 是**机密客户端 (Confidential Client)**
- 后端代码运行在服务器上，可以安全存储 client_secret
- 所以 `gaas-backend` 的 Client authentication 是 ON

---

## 验证配置

创建完成后，验证：

1. **Clients 列表**中应该能看到 `gaas-frontend`
2. **Client authentication** 应该是 **OFF**
3. **Standard flow** 应该是 **ON**

### 测试登录链接

在浏览器中访问以下链接测试：

```
https://auth.aizcspace.com/realms/gaas-platform/protocol/openid-connect/auth?client_id=gaas-frontend&response_type=code&redirect_uri=https://www.aizcspace.com/auth/callback&scope=openid
```

应该能看到 Keycloak 登录页面（而不是 "We are sorry..." 错误）。

---

## 下一步

创建 `gaas-frontend` 客户端后，还需要确认：

1. ✅ **GitHub Identity Provider** 已配置（你截图显示已配置）
2. ✅ **Google Identity Provider** 是否已配置？
   - 如果没有，需要同样添加 Google Provider

配置完成后，前端第三方登录应该就能正常工作了。

---

## 如果还有问题

如果创建客户端后仍然报错，请提供：
1. 浏览器中看到的完整错误信息
2. 浏览器地址栏中的完整 URL
3. Keycloak 日志中的错误（如果有）
