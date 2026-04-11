# Keycloak 第三方登录配置诊断指南

## 问题描述

当前错误：**"We are sorry..."** 页面出现在尝试使用 Google 或 GitHub 登录时。

## 根本原因

这个错误通常表示 Keycloak 中**没有配置对应的 Identity Provider**，或者配置不正确。

---

## 检查清单

### 1. 登录 Keycloak Admin Console

访问: `https://auth.aizcspace.com/admin`

使用管理员账号登录

---

### 2. 检查 Realm 配置

1. 确保选择了正确的 Realm: **`gaas-platform`**
2. 点击左侧菜单 **Identity Providers**

---

### 3. 检查 Google Identity Provider

#### 3.1 添加 Google IdP (如果不存在)

1. 点击 **Add provider** → 选择 **Google**
2. 填写以下配置：

| 字段 | 值 | 说明 |
|------|-----|------|
| Alias | `google` | 必须与前端 `kc_idp_hint=google` 匹配 |
| Display Name | `Google` | 显示名称 |
| Enabled | `ON` | 必须启用 |

#### 3.2 配置 Google OAuth 凭据

| 字段 | 值 | 获取位置 |
|------|-----|----------|
| Client ID | 你的 Google Client ID | Google Cloud Console |
| Client Secret | 你的 Google Client Secret | Google Cloud Console |

**注意**: 这些凭据需要在 [Google Cloud Console](https://console.cloud.google.com/) 中创建：

1. 进入 APIs & Services → Credentials
2. 点击 **Create Credentials** → **OAuth 2.0 Client ID**
3. 应用类型选择 **Web application**
4. 添加 Authorized redirect URI:
   ```
   https://auth.aizcspace.com/realms/gaas-platform/broker/google/endpoint
   ```

---

### 4. 检查 GitHub Identity Provider

#### 4.1 添加 GitHub IdP (如果不存在)

1. 点击 **Add provider** → 选择 **GitHub**
2. 填写以下配置：

| 字段 | 值 | 说明 |
|------|-----|------|
| Alias | `github` | 必须与前端 `kc_idp_hint=github` 匹配 |
| Display Name | `GitHub` | 显示名称 |
| Enabled | `ON` | 必须启用 |

#### 4.2 配置 GitHub OAuth 凭据

| 字段 | 值 | 获取位置 |
|------|-----|----------|
| Client ID | 你的 GitHub Client ID | GitHub Developer Settings |
| Client Secret | 你的 GitHub Client Secret | GitHub Developer Settings |

**注意**: 这些凭据需要在 GitHub 中创建：

1. 进入 Settings → Developer settings → OAuth Apps
2. 点击 **New OAuth App**
3. 填写信息：
   - Application name: `GAAS Platform`
   - Homepage URL: `https://www.aizcspace.com`
   - Authorization callback URL:
     ```
     https://auth.aizcspace.com/realms/gaas-platform/broker/github/endpoint
     ```

---

### 5. 验证配置

配置完成后，可以通过以下方式验证：

#### 5.1 直接访问 Keycloak 登录页

```
https://auth.aizcspace.com/realms/gaas-platform/protocol/openid-connect/auth?client_id=gaas-frontend&response_type=code&redirect_uri=https://www.aizcspace.com/auth/callback&scope=openid
```

应该能看到 Google 和 GitHub 的登录按钮。

#### 5.2 检查前端跳转 URL

前端生成的 URL 格式：

**Google:**
```
https://auth.aizcspace.com/realms/gaas-platform/protocol/openid-connect/auth?
  client_id=gaas-frontend&
  response_type=code&
  redirect_uri=https://www.aizcspace.com/auth/callback&
  scope=openid&
  kc_idp_hint=google&
  state={"provider":"google","returnTo":"/console/dashboard"}
```

**GitHub:**
```
https://auth.aizcspace.com/realms/gaas-platform/protocol/openid-connect/auth?
  client_id=gaas-frontend&
  response_type=code&
  redirect_uri=https://www.aizcspace.com/auth/callback&
  scope=openid&
  kc_idp_hint=github&
  state={"provider":"github","returnTo":"/console/dashboard"}
```

---

### 6. 常见问题

#### 问题 1: "We are sorry... Invalid parameter: redirect_uri"

**原因**: Keycloak Client 配置中的 Valid Redirect URIs 不匹配

**解决**:
1. 进入 Clients → `gaas-frontend`
2. 在 **Valid Redirect URIs** 中添加：
   ```
   https://www.aizcspace.com/auth/callback
   https://www.aizcspace.com/*
   ```

#### 问题 2: "We are sorry... Identity Provider not found"

**原因**: `kc_idp_hint` 参数值与 Keycloak 中的 Alias 不匹配

**解决**:
- 确保 Identity Provider 的 Alias 是 `google` 或 `github`（小写）
- 检查 IdP 是否已启用

#### 问题 3: "We are sorry... Client not found"

**原因**: `client_id` 参数值与 Keycloak 中的 Client 不匹配

**解决**:
- 确保 Client ID 是 `gaas-frontend`
- 检查 Client 是否已启用

#### 问题 4: Google/GitHub 登录后返回错误

**原因**: OAuth App 配置中的回调 URL 不正确

**解决**:
- Google Cloud Console 中的 Authorized redirect URI 必须是：
  ```
  https://auth.aizcspace.com/realms/gaas-platform/broker/google/endpoint
  ```
- GitHub OAuth App 中的 Authorization callback URL 必须是：
  ```
  https://auth.aizcspace.com/realms/gaas-platform/broker/github/endpoint
  ```

---

### 7. 前端环境变量检查

确保前端 `.env.production` 配置正确：

```bash
VITE_KEYCLOAK_URL=https://auth.aizcspace.com
VITE_KEYCLOAK_REALM=gaas-platform
VITE_KEYCLOAK_CLIENT_ID=gaas-frontend
```

---

### 8. 快速诊断命令

如果你想让我帮你检查 Keycloak 配置，请提供以下信息：

1. **Keycloak 版本** (在 Admin Console 底部查看)
2. **Identity Providers 列表截图** 或列表内容
3. **gaas-frontend Client 配置截图**
4. **错误页面的完整 URL** (浏览器地址栏中的完整链接)

---

## 配置示例

### Keycloak Identity Provider 配置示例

```json
{
  "alias": "google",
  "displayName": "Google",
  "providerId": "google",
  "enabled": true,
  "updateProfileFirstLoginMode": "on",
  "trustEmail": true,
  "storeToken": false,
  "addReadTokenRoleOnCreate": false,
  "authenticateByDefault": false,
  "linkOnly": false,
  "firstBrokerLoginFlowAlias": "first broker login",
  "config": {
    "clientId": "YOUR_GOOGLE_CLIENT_ID",
    "clientSecret": "YOUR_GOOGLE_CLIENT_SECRET",
    "useJwksUrl": "true"
  }
}
```

```json
{
  "alias": "github",
  "displayName": "GitHub",
  "providerId": "github",
  "enabled": true,
  "updateProfileFirstLoginMode": "on",
  "trustEmail": true,
  "storeToken": false,
  "addReadTokenRoleOnCreate": false,
  "authenticateByDefault": false,
  "linkOnly": false,
  "firstBrokerLoginFlowAlias": "first broker login",
  "config": {
    "clientId": "YOUR_GITHUB_CLIENT_ID",
    "clientSecret": "YOUR_GITHUB_CLIENT_SECRET"
  }
}
```

---

## 下一步

请检查以上配置，特别是：

1. ✅ Identity Providers 中是否有 Google 和 GitHub
2. ✅ 它们的 Alias 是否分别是 `google` 和 `github`
3. ✅ 它们是否已启用 (Enabled = ON)
4. ✅ Client ID 和 Client Secret 是否正确配置

如果配置都正确但仍然报错，请告诉我：
- 完整的错误页面 URL
- Keycloak 日志中的错误信息 (如果有)
