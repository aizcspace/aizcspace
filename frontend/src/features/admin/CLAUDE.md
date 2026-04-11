# Admin Module - 管理后台模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

Admin 模块是 GAAS Platform 的管理后台，提供系统管理功能：
- 📊 **仪表盘** - 系统概览和统计
- 👥 **用户管理** - 用户列表和操作
- 🤖 **AI 代理管理** - Agent 配置和管理
- 🔐 **安全设置** - 安全配置
- 📈 **监控** - 系统监控

---

## 目录结构

```
admin/
├── pages/
│   └── AdminDashboardPage.tsx
├── components/
│   ├── AdminDashboard.tsx
│   ├── DataTable.tsx           # 通用数据表格
│   ├── DynamicForm.tsx         # 动态表单
│   └── RoutingConfigPanel.tsx
└── hooks/
```

---

## 页面列表

### AdminDashboardPage - 管理仪表盘

**功能**：
- 系统状态概览
- 统计数据展示
- 快捷操作入口

### AdminSecurityPage - 安全设置

**功能**：
- API 密钥管理
- Webhook 配置
- 安全日志

---

## 核心组件

### DataTable - 数据表格

**Props**：
```typescript
interface DataTableProps<T> {
  data: T[];
  columns: Column<T>[];
  selectable?: boolean;
  pagination?: Pagination;
  onSort?: (column: string, direction: 'asc' | 'desc') => void;
  onPageChange?: (page: number) => void;
}
```

### DynamicForm - 动态表单

**功能**：
- 根据 schema 生成表单
- 支持多种输入类型
- 表单验证

---

## 状态管理

```typescript
interface AdminState {
  users: User[];
  agents: Agent[];
  stats: SystemStats;
  loading: boolean;
}
```

---

## 权限控制

```typescript
const adminRoles = ['admin', 'super_admin'];
const requiredRole = 'admin';

// 权限检查
function requireAdmin(role: string): boolean {
  return adminRoles.includes(role);
}
```

---

## 开发进度

| 页面 | 状态 |
|------|------|
| Dashboard | 🔄 |
| Users | 🔄 |
| Agents | 🔄 |
| Settings | 🔄 |

---

**最后更新**: 2026-03-29
**版本**: v1.0.0
