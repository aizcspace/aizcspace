# Utils Module - 工具函数模块

> 版本: v1.0 | 更新: 2026-04-06 | 状态: ✅

## 模块概述

工具函数库：
- 🔧 通用函数
- 📝 格式化
- ✅ 验证
- 🔐 认证工具

## 主要工具

| 函数 | 说明 |
|------|------|
| formatDate | 日期格式化 |
| formatCurrency | 货币格式化 |
| validateEmail | 邮箱验证 |
| cn | className 合并 |

## 认证工具 (auth.ts)

统一认证状态管理工具，解决登录注册逻辑中的问题：

### 主要功能

| 函数 | 说明 |
|------|------|
| createAuthData | 创建统一的认证数据对象 |
| saveAuthData | 保存认证数据到 localStorage |
| loadAuthData | 从 localStorage 加载认证数据 |
| clearAuthData | 清除所有认证数据 |
| isTokenExpired | 检查 Token 是否过期 |
| isAuthDataValid | 检查认证数据是否有效 |
| isAdmin | 统一的用户权限检查函数 |
| redirectAfterLogin | 登录后的统一跳转函数 |
| setAuthCookie | 设置认证 Cookie |
| emitAuthChange | 触发认证状态变化事件 |

### 解决的问题

1. **认证状态存储格式不一致** - 统一使用 `AuthData` 接口
2. **登录状态检查逻辑冲突** - 统一的 `checkAuth` 逻辑
3. **跳转逻辑分散** - 统一的 `redirectAfterLogin` 函数
4. **权限检查重复** - 统一的 `isAdmin` 函数
5. **竞争条件** - 移除多次 `checkAuth` 调用，使用事件通知机制

**最后更新**: 2026-04-06