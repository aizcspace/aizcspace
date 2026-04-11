# 废弃代码清理报告

## 分析日期
2026-03-22

## 仍在使用的 pages/ 文件

以下文件在 App.tsx 中被导入，仍在使用：

1. **ProjectDashboardPreview.tsx** - 预览页面
2. **TalentMarketPreview.tsx** - 预览页面
3. **TokenEconomyPreview.tsx** - 预览页面
4. **TokenEconomyPage.tsx** - ✅ 已修复，现在正确导出控制台组件
5. **TokenEconomyMiningPage.tsx** - 挖矿页面
6. **TokenMarketPreview.tsx** - 预览页面
7. **AIModelMarketPreview.tsx** - 预览页面
8. **CommunityForumPreview.tsx** - 预览页面
9. **ProjectPromotionPreview.tsx** - 预览页面
10. **WalletTestPage.tsx** - 测试页面

## 废弃的 pages/ 文件（可以删除）

以下文件不再被使用，可以安全删除：

### 高优先级删除（确认未使用）

1. **DashboardPage.tsx** - 未被导入，console dashboard 使用 features/console/DashboardPage.tsx
2. **LoginPage.tsx** - 未被导入，使用 features/auth/LoginPage.tsx
3. **OrganizationPage.tsx** - ❌ 已废弃，现在使用 features/console/organizations/OrganizationsPage.tsx
4. **TokenEconomyPage.optimized.tsx** - 旧版本，未使用
5. **ProjectDashboardPreview.improved.tsx** - 旧版本，未使用
6. **AdminPage.tsx** - 未被导入，admin 使用 features/admin/ 下的组件
7. **admin/** 目录 - 空的或废弃的
8. **Admin/** 目录 - 可能重复

### 可能废弃的文件（需要进一步确认）

1. **MeetingTestPage.tsx** - 已注释掉导入，暂时禁用
2. **PrivacyPolicyPage.tsx** - 未在 App.tsx 中导入
3. **TermsOfServicePage.tsx** - 未在 App.tsx 中导入

## 废弃的 features/ 模块

1. **features/wallet/** - ❌ 已废弃，现在使用 features/console/wallet/
   - 包含可能导致错误的 wagmi hooks 实现
   - 已由 features/console/wallet/WalletPage.tsx 替代

## 重复路由（已修复）

✅ **已修复**: personal-settings 路由在第306行重复定义 - 已删除重复

## 建议清理操作

### 立即删除（确认安全）

```bash
# 废弃页面
rm src/pages/DashboardPage.tsx
rm src/pages/LoginPage.tsx
rm src/pages/OrganizationPage.tsx
rm src/pages/TokenEconomyPage.optimized.tsx
rm src/pages/ProjectDashboardPreview.improved.tsx
rm src/pages/AdminPage.tsx

# 废弃目录
rm -rf src/pages/admin/
rm -rf src/pages/Admin/

# 废弃 wallet 模块（已被 console/wallet 替代）
rm -rf src/features/wallet/
```

### 需要确认的删除

```bash
# 这些页面可能通过其他方式使用（如直接链接）
# 需要检查是否有直接访问这些页面的链接
rm src/pages/PrivacyPolicyPage.tsx
rm src/pages/TermsOfServicePage.tsx
rm src/pages/MeetingTestPage.tsx
```

## 清理后的代码结构

```
src/
├── pages/                      # 保留的页面
│   ├── ProjectDashboardPreview.tsx
│   ├── TalentMarketPreview.tsx
│   ├── TokenEconomyPreview.tsx
│   ├── TokenEconomyPage.tsx     # 重定向到 console
│   ├── TokenEconomyMiningPage.tsx
│   ├── TokenMarketPreview.tsx
│   ├── AIModelMarketPreview.tsx
│   ├── CommunityForumPreview.tsx
│   ├── ProjectPromotionPreview.tsx
│   └── WalletTestPage.tsx
├── features/
│   ├── console/                 # 主控制台功能
│   │   ├── wallet/             # ✅ 现在使用这个
│   │   ├── organizations/      # ✅ 现在使用这个
│   │   ├── token-economy/      # ✅ 现在使用这个
│   │   └── ...
│   └── wallet/                  # ❌ 已删除（废弃）
```

## 代码清理收益

1. **减少混淆** - 删除不再使用的组件，避免开发者困惑
2. **减小包体积** - 删除无用代码，减少构建产物大小
3. **提高可维护性** - 代码结构更清晰，更容易维护
4. **避免错误** - 删除有问题的 wallet 实现，避免运行时错误

---

**执行状态**: 待执行
**建议**: 先删除确认安全的文件，再处理需要确认的文件
