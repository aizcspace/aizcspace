# Settings（设置前端 - Console 子功能）

## 📋 参考项目

本模块参考以下开源项目实现：

### 主要参考
- **GitHub Settings**: `../../../references/github/`
  - 核心文件: `app/assets/modules/github/settings/` - 设置页面
  - 核心文件: `app/assets/modules/github/user-settings/` - 用户设置
  - 用途: 设置页面布局、导航设计、表单交互

- **Vercel Dashboard Settings**: `../../../references/vercel/`
  - 核心文件: `packages/ui/src/settings/` - 设置组件
  - 核心文件: `packages/ui/src/forms/` - 表单组件
  - 用途: 现代设置界面、实时保存、表单验证

- **Stripe Dashboard**: `../../../references/stripe-dashboard/`
  - 核心文件: `src/components/settings/` - 账单设置
  - 核心文件: `src/components/security/` - 安全设置
  - 用途: 账单管理、支付方式、安全设置

### 辅助参考
- **React Hook Form**: `../../../references/react-hook-form/`
  - 核心文件: `src/` - 表单管理
  - 用途: 表单状态管理、验证

- **Zod**: `../../../references/zod/`
  - 核心文件: `src/` - 数据验证
  - 用途: 表单验证规则

- **React Toastify**: `../../../references/react-toastify/`
  - 核心文件: `src/` - 通知提示
  - 用途: 保存成功/失败提示

## 架构对比

**GitHub Settings 架构**:
```
GitHub Settings:
├── Navigation (导航)
│   ├── Sidebar Navigation (侧边栏导航)
│   │   ├── Profile (个人资料)
│   │   ├── Account (账户)
│   │   ├── Security (安全)
│   │   ├── Emails (邮箱)
│   │   ├── Notifications (通知)
│   │   └── Billing (账单)
│   ├── Active State (激活状态)
│   └── Icon + Label (图标 + 标签)
├── Profile Settings (个人资料设置)
│   ├── Avatar Upload (头像上传)
│   ├── Display Name (显示名称)
│   ├── Bio (个人简介)
│   ├── Company (公司)
│   └── Location (位置)
├── Security Settings (安全设置)
│   ├── Password Change (修改密码)
│   ├── Two-Factor Auth (两步验证)
│   ├── SSH Keys (SSH 密钥)
│   ├── GPG Keys (GPG 密钥)
│   └── Active Sessions (活动会话)
└── Notification Settings (通知设置)
    ├── Email Notifications (邮件通知)
    ├── Web Notifications (网页通知)
    ├── Mobile Notifications (移动通知)
    └── Notification Preferences (通知偏好)
```

**Vercel Dashboard Settings 架构**:
```
Vercel Dashboard Settings:
├── Layout (布局)
│   ├── Sidebar (侧边栏)
│   │   ├── Sticky Navigation (固定导航)
│   │   ├── Section Groups (分组)
│   │   └── Active Indicator (激活指示器)
│   └── Content Area (内容区)
│       ├── Page Header (页面头部)
│       ├── Form Sections (表单区块)
│       └── Action Buttons (操作按钮)
├── Form Handling (表单处理)
│   ├── Auto Save (自动保存)
│   ├── Validation (验证)
│   ├── Error Display (错误显示)
│   └── Success Feedback (成功反馈)
├── Team Settings (团队设置)
│   ├── Team Members (团队成员)
│   ├── Invitations (邀请)
│   ├── Roles & Permissions (角色权限)
│   └── Team Billing (团队账单)
└── Project Settings (项目设置)
    ├── General (常规)
    ├── Environment Variables (环境变量)
    ├── Domains (域名)
    └── Git Integration (Git 集成)
```

**Stripe Dashboard 架构**:
```
Stripe Dashboard:
├── Billing Settings (账单设置)
│   ├── Current Plan (当前套餐)
│   │   ├── Plan Details (套餐详情)
│   │   ├── Usage Stats (使用统计)
│   │   └── Upgrade/Downgrade (升级/降级)
│   ├── Payment Methods (支付方式)
│   │   ├── Credit Cards (信用卡)
│   │   ├── Bank Accounts (银行账户)
│   │   └── Default Method (默认方式)
│   ├── Invoices (发票)
│   │   ├── Invoice List (发票列表)
│   │   ├── Download PDF (下载 PDF)
│   │   └── Payment Status (支付状态)
│   └── Billing History (账单历史)
│       ├── Transaction List (交易列表)
│       ├── Filters (筛选)
│       └── Export (导出)
├── Security Settings (安全设置)
│   ├── API Keys (API 密钥)
│   │   ├── Publishable Key (可发布密钥)
│   │   ├── Secret Key (密钥)
│   │   └── Restricted Keys (受限密钥)
│   ├── Webhooks (Webhooks)
│   │   ├── Endpoint URLs (端点 URL)
│   │   ├── Event Types (事件类型)
│   │   └── Signing Secret (签名密钥)
│   └── Audit Log (审计日志)
│       ├── Activity Log (活动日志)
│       ├── User Actions (用户操作)
│       └── System Events (系统事件)
└── Account Settings (账户设置)
    ├── Business Details (业务详情)
    ├── Tax Information (税务信息)
    └── Payout Schedule (付款计划)
```

**GAAS Settings 适配**:
```
GAAS Settings (Console 子功能):
├── Navigation Layout - 参考 GitHub + Vercel
│   ├── Sidebar Navigation (侧边栏导航)
│   │   ├── Profile (个人资料)
│   │   ├── Security (安全设置)
│   │   ├── CLI Config (CLI 配置)
│   │   ├── Notifications (通知设置)
│   │   ├── Billing (账单订阅)
│   │   └── Workspace (工作空间设置)
│   ├── Active State (激活状态)
│   ├── Icon + Label (图标 + 标签)
│   └── Responsive Collapse (响应式折叠)
├── Profile Settings - 参考 GitHub
│   ├── Avatar Upload (头像上传)
│   │   ├── Image Preview (图片预览)
│   │   ├── Upload Button (上传按钮)
│   │   └── Crop & Resize (裁剪调整)
│   ├── Display Name (显示名称)
│   ├── Email (邮箱 - 只读)
│   ├── Bio (个人简介)
│   ├── Company (公司)
│   └── Location (位置)
├── Security Settings - 参考 GitHub + Stripe
│   ├── Password Change (修改密码)
│   │   ├── Current Password (当前密码)
│   │   ├── New Password (新密码)
│   │   ├── Confirm Password (确认密码)
│   │   └── Strength Indicator (强度指示器)
│   ├── Two-Factor Auth (两步验证)
│   │   ├── Enable/Disable (启用/禁用)
│   │   ├── QR Code (二维码)
│   │   ├── Backup Codes (备份码)
│   │   └── Verify Code (验证码)
│   ├── Active Sessions (活动会话)
│   │   ├── Device List (设备列表)
│   │   ├── Location & IP (位置和 IP)
│   │   ├── Last Active (最后活动)
│   │   └── Revoke Session (撤销会话)
│   └── API Keys (API 密钥)
│       ├── Key List (密钥列表)
│       ├── Create Key (创建密钥)
│       ├── Revoke Key (撤销密钥)
│       └── Permissions (权限)
├── CLI Settings - GAAS 特有
│   ├── Default CLI (默认 CLI)
│   │   ├── CLI Selection (CLI 选择)
│   │   │   ├── Claude CLI
│   │   │   ├── Gemini CLI
│   │   │   ├── GitHub Copilot
│   │   │   └── Kiro CLI
│   │   └── Version Info (版本信息)
│   ├── CLI Authentication (CLI 认证)
│   │   ├── Auth Status (认证状态)
│   │   ├── Token Management (令牌管理)
│   │   └── Refresh Token (刷新令牌)
│   └── Auto Update (自动更新)
│       ├── Enable/Disable (启用/禁用)
│       ├── Update Channel (更新渠道)
│       └── Update History (更新历史)
├── Notification Settings - 参考 GitHub
│   ├── Notification Types (通知类型)
│   │   ├── Workflow Completed (工作流完成)
│   │   ├── Credit Low (积分不足)
│   │   ├── Dividend Received (收到分红)
│   │   └── Model Approved (模型审核)
│   ├── Notification Channels (通知渠道)
│   │   ├── Email (邮件)
│   │   ├── Push (推送)
│   │   └── SMS (短信)
│   └── Do Not Disturb (免打扰)
│       ├── Time Range (时间范围)
│       └── Exceptions (例外)
├── Billing Settings - 参考 Stripe
│   ├── Current Subscription (当前订阅)
│   │   ├── Plan Name (套餐名称)
│   │   ├── Price (价格)
│   │   ├── Status (状态)
│   │   ├── Next Billing Date (下次续费)
│   │   └── Auto Renew (自动续费)
│   ├── Payment Methods (支付方式)
│   │   ├── Credit Card (信用卡)
│   │   ├── Alipay (支付宝)
│   │   ├── WeChat Pay (微信支付)
│   │   └── Crypto (加密货币)
│   ├── Invoice History (发票历史)
│   │   ├── Invoice List (发票列表)
│   │   ├── Download PDF (下载 PDF)
│   │   └── Payment Status (支付状态)
│   └── Usage Stats (使用统计)
│       ├── API Calls (API 调用)
│       ├── Storage (存储)
│       └── Bandwidth (带宽)
└── Workspace Settings - 参考 Vercel
    ├── Workspace Info (工作空间信息)
    ├── Resource Quota (资源配额)
    ├── Environment Variables (环境变量)
    └── Danger Zone (危险区域)
        ├── Delete Workspace (删除工作空间)
        └── Transfer Ownership (转移所有权)
```

## 模块职责

Settings 前端模块负责：
1. 用户个人设置
2. 工作空间设置
3. CLI 配置管理
4. 通知偏好设置
5. 安全设置
6. 账单和订阅管理

## 目录结构

```
settings/
├── components/          # 组件
│   ├── ProfileSettings.tsx    # 个人资料
│   ├── SecuritySettings.tsx   # 安全设置
│   ├── CLISettings.tsx        # CLI 配置
│   ├── NotificationSettings.tsx # 通知设置
│   ├── BillingSettings.tsx    # 账单设置
│   └── WorkspaceSettings.tsx  # 工作空间设置
├── hooks/               # Hooks
│   ├── useSettings.ts
│   └── useProfile.ts
├── api/                 # API 调用
│   └── settings.ts
└── index.tsx            # 入口
```

## 核心组件

### 1. 设置导航

```tsx
// index.tsx
export function Settings() {
  const [activeTab, setActiveTab] = useState('profile')

  const tabs = [
    { id: 'profile', label: '个人资料', icon: User },
    { id: 'security', label: '安全设置', icon: Shield },
    { id: 'cli', label: 'CLI 配置', icon: Terminal },
    { id: 'notifications', label: '通知设置', icon: Bell },
    { id: 'billing', label: '账单订阅', icon: CreditCard },
    { id: 'workspace', label: '工作空间', icon: Briefcase },
  ]

  return (
    <div className="flex h-full">
      {/* 侧边栏 */}
      <div className="w-64 border-r bg-gray-50 p-4">
        <nav className="space-y-1">
          {tabs.map(tab => (
            <button
              key={tab.id}
              onClick={() => setActiveTab(tab.id)}
              className={cn(
                'flex items-center w-full px-3 py-2 rounded-lg text-sm',
                activeTab === tab.id
                  ? 'bg-white shadow text-blue-600'
                  : 'text-gray-700 hover:bg-white'
              )}
            >
              <tab.icon className="w-5 h-5 mr-3" />
              {tab.label}
            </button>
          ))}
        </nav>
      </div>

      {/* 内容区 */}
      <div className="flex-1 p-8 overflow-y-auto">
        {activeTab === 'profile' && <ProfileSettings />}
        {activeTab === 'security' && <SecuritySettings />}
        {activeTab === 'cli' && <CLISettings />}
        {activeTab === 'notifications' && <NotificationSettings />}
        {activeTab === 'billing' && <BillingSettings />}
        {activeTab === 'workspace' && <WorkspaceSettings />}
      </div>
    </div>
  )
}
```

### 2. 个人资料设置

```tsx
// components/ProfileSettings.tsx
export function ProfileSettings() {
  const { profile, updateProfile, loading } = useProfile()
  const [form, setForm] = useState(profile)

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    try {
      await updateProfile(form)
      toast.success('保存成功')
    } catch (error) {
      toast.error('保存失败')
    }
  }

  return (
    <div className="max-w-2xl">
      <h2 className="text-2xl font-bold mb-6">个人资料</h2>

      <form onSubmit={handleSubmit} className="space-y-6">
        {/* 头像 */}
        <div>
          <Label>头像</Label>
          <div className="flex items-center space-x-4 mt-2">
            <Avatar className="w-20 h-20">
              <AvatarImage src={form.avatar} />
              <AvatarFallback>{form.displayName?.[0]}</AvatarFallback>
            </Avatar>
            <Button type="button" variant="outline">
              上传头像
            </Button>
          </div>
        </div>

        {/* 显示名称 */}
        <div>
          <Label>显示名称</Label>
          <Input
            value={form.displayName}
            onChange={(e) => setForm({ ...form, displayName: e.target.value })}
          />
        </div>

        {/* 邮箱 */}
        <div>
          <Label>邮箱</Label>
          <Input value={form.email} disabled />
          <p className="text-sm text-gray-500 mt-1">
            邮箱不可修改
          </p>
        </div>

        {/* 个人简介 */}
        <div>
          <Label>个人简介</Label>
          <Textarea
            value={form.bio}
            onChange={(e) => setForm({ ...form, bio: e.target.value })}
            rows={4}
            placeholder="介绍一下自己..."
          />
        </div>

        {/* 公司 */}
        <div>
          <Label>公司</Label>
          <Input
            value={form.company}
            onChange={(e) => setForm({ ...form, company: e.target.value })}
            placeholder="公司名称"
          />
        </div>

        {/* 位置 */}
        <div>
          <Label>位置</Label>
          <Input
            value={form.location}
            onChange={(e) => setForm({ ...form, location: e.target.value })}
            placeholder="城市, 国家"
          />
        </div>

        <Button type="submit" disabled={loading}>
          {loading ? '保存中...' : '保存更改'}
        </Button>
      </form>
    </div>
  )
}
```

### 3. 安全设置

```tsx
// components/SecuritySettings.tsx
export function SecuritySettings() {
  const [showPasswordForm, setShowPasswordForm] = useState(false)

  return (
    <div className="max-w-2xl space-y-8">
      <div>
        <h2 className="text-2xl font-bold mb-6">安全设置</h2>
      </div>

      {/* 修改密码 */}
      <Card>
        <CardHeader>
          <CardTitle>密码</CardTitle>
          <CardDescription>修改您的登录密码</CardDescription>
        </CardHeader>
        <CardContent>
          {!showPasswordForm ? (
            <Button onClick={() => setShowPasswordForm(true)}>
              修改密码
            </Button>
          ) : (
            <PasswordChangeForm onCancel={() => setShowPasswordForm(false)} />
          )}
        </CardContent>
      </Card>

      {/* 两步验证 */}
      <Card>
        <CardHeader>
          <CardTitle>两步验证</CardTitle>
          <CardDescription>增强账户安全性</CardDescription>
        </CardHeader>
        <CardContent>
          <TwoFactorAuth />
        </CardContent>
      </Card>

      {/* 登录设备 */}
      <Card>
        <CardHeader>
          <CardTitle>登录设备</CardTitle>
          <CardDescription>管理您的登录设备</CardDescription>
        </CardHeader>
        <CardContent>
          <ActiveSessions />
        </CardContent>
      </Card>

      {/* API Keys */}
      <Card>
        <CardHeader>
          <CardTitle>API Keys</CardTitle>
          <CardDescription>管理您的 API 密钥</CardDescription>
        </CardHeader>
        <CardContent>
          <APIKeyManager />
        </CardContent>
      </Card>
    </div>
  )
}
```

### 4. CLI 配置

```tsx
// components/CLISettings.tsx
export function CLISettings() {
  const { cliConfig, updateConfig } = useCLIConfig()

  return (
    <div className="max-w-2xl space-y-8">
      <div>
        <h2 className="text-2xl font-bold mb-6">CLI 配置</h2>
      </div>

      {/* 默认 CLI */}
      <Card>
        <CardHeader>
          <CardTitle>默认 CLI</CardTitle>
          <CardDescription>选择默认使用的 CLI 工具</CardDescription>
        </CardHeader>
        <CardContent>
          <Select
            value={cliConfig.defaultCLI}
            onValueChange={(value) => updateConfig({ defaultCLI: value })}
          >
            <SelectTrigger>
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="claude">Claude CLI</SelectItem>
              <SelectItem value="gemini">Gemini CLI</SelectItem>
              <SelectItem value="copilot">GitHub Copilot</SelectItem>
              <SelectItem value="kiro">Kiro CLI</SelectItem>
            </SelectContent>
          </Select>
        </CardContent>
      </Card>

      {/* CLI 认证 */}
      <Card>
        <CardHeader>
          <CardTitle>CLI 认证</CardTitle>
          <CardDescription>管理各 CLI 的认证信息</CardDescription>
        </CardHeader>
        <CardContent>
          <CLIAuthManager />
        </CardContent>
      </Card>

      {/* 自动更新 */}
      <Card>
        <CardHeader>
          <CardTitle>自动更新</CardTitle>
          <CardDescription>CLI 工具自动更新设置</CardDescription>
        </CardHeader>
        <CardContent>
          <div className="flex items-center justify-between">
            <div>
              <p className="font-medium">启用自动更新</p>
              <p className="text-sm text-gray-500">
                自动更新 CLI 工具到最新版本
              </p>
            </div>
            <Switch
              checked={cliConfig.autoUpdate}
              onCheckedChange={(checked) => updateConfig({ autoUpdate: checked })}
            />
          </div>
        </CardContent>
      </Card>
    </div>
  )
}
```

### 5. 通知设置

```tsx
// components/NotificationSettings.tsx
export function NotificationSettings() {
  const { preferences, updatePreferences } = useNotificationPreferences()

  const notificationTypes = [
    {
      id: 'workflow_completed',
      label: '工作流完成',
      description: '工作流执行完成时通知',
    },
    {
      id: 'credit_low',
      label: '积分不足',
      description: '积分余额低于阈值时通知',
    },
    {
      id: 'dividend_received',
      label: '收到分红',
      description: '投资项目分红时通知',
    },
    {
      id: 'model_approved',
      label: '模型审核',
      description: '模型审核结果通知',
    },
  ]

  return (
    <div className="max-w-2xl space-y-8">
      <div>
        <h2 className="text-2xl font-bold mb-6">通知设置</h2>
      </div>

      {/* 通知渠道 */}
      <Card>
        <CardHeader>
          <CardTitle>通知渠道</CardTitle>
        </CardHeader>
        <CardContent className="space-y-4">
          {notificationTypes.map(type => (
            <div key={type.id} className="flex items-start justify-between">
              <div className="flex-1">
                <p className="font-medium">{type.label}</p>
                <p className="text-sm text-gray-500">{type.description}</p>
              </div>
              <div className="flex space-x-4">
                <div className="flex items-center space-x-2">
                  <Checkbox
                    checked={preferences[type.id]?.email}
                    onCheckedChange={(checked) =>
                      updatePreferences(type.id, 'email', checked)
                    }
                  />
                  <label className="text-sm">邮件</label>
                </div>
                <div className="flex items-center space-x-2">
                  <Checkbox
                    checked={preferences[type.id]?.push}
                    onCheckedChange={(checked) =>
                      updatePreferences(type.id, 'push', checked)
                    }
                  />
                  <label className="text-sm">推送</label>
                </div>
              </div>
            </div>
          ))}
        </CardContent>
      </Card>

      {/* 免打扰时间 */}
      <Card>
        <CardHeader>
          <CardTitle>免打扰时间</CardTitle>
          <CardDescription>设置不接收通知的时间段</CardDescription>
        </CardHeader>
        <CardContent>
          <div className="flex items-center space-x-4">
            <Input type="time" defaultValue="22:00" />
            <span>至</span>
            <Input type="time" defaultValue="08:00" />
          </div>
        </CardContent>
      </Card>
    </div>
  )
}
```

### 6. 账单订阅

```tsx
// components/BillingSettings.tsx
export function BillingSettings() {
  const { subscription, invoices } = useBilling()

  return (
    <div className="max-w-2xl space-y-8">
      <div>
        <h2 className="text-2xl font-bold mb-6">账单与订阅</h2>
      </div>

      {/* 当前订阅 */}
      <Card>
        <CardHeader>
          <CardTitle>当前订阅</CardTitle>
        </CardHeader>
        <CardContent>
          {subscription ? (
            <div className="space-y-4">
              <div className="flex justify-between items-center">
                <div>
                  <p className="font-semibold text-lg">{subscription.planName}</p>
                  <p className="text-sm text-gray-500">
                    ¥{subscription.price}/月
                  </p>
                </div>
                <Badge>{subscription.status}</Badge>
              </div>

              <div className="text-sm text-gray-600">
                <p>下次续费: {subscription.nextBillingDate}</p>
                <p>自动续费: {subscription.autoRenew ? '已开启' : '已关闭'}</p>
              </div>

              <div className="flex space-x-2">
                <Button variant="outline">升级套餐</Button>
                <Button variant="outline">取消订阅</Button>
              </div>
            </div>
          ) : (
            <div>
              <p className="text-gray-600 mb-4">您当前没有订阅套餐</p>
              <Button>查看套餐</Button>
            </div>
          )}
        </CardContent>
      </Card>

      {/* 发票历史 */}
      <Card>
        <CardHeader>
          <CardTitle>发票历史</CardTitle>
        </CardHeader>
        <CardContent>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>日期</TableHead>
                <TableHead>金额</TableHead>
                <TableHead>状态</TableHead>
                <TableHead>操作</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {invoices.map(invoice => (
                <TableRow key={invoice.id}>
                  <TableCell>{invoice.date}</TableCell>
                  <TableCell>¥{invoice.amount}</TableCell>
                  <TableCell>
                    <Badge variant={invoice.paid ? 'success' : 'warning'}>
                      {invoice.paid ? '已支付' : '未支付'}
                    </Badge>
                  </TableCell>
                  <TableCell>
                    <Button variant="ghost" size="sm">
                      下载
                    </Button>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </CardContent>
      </Card>
    </div>
  )
}
```

## Hooks

```typescript
// hooks/useSettings.ts
export function useSettings() {
  const [settings, setSettings] = useState<Settings | null>(null)
  const [loading, setLoading] = useState(false)

  const updateSettings = async (updates: Partial<Settings>) => {
    setLoading(true)
    try {
      const updated = await api.updateSettings(updates)
      setSettings(updated)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    const fetchSettings = async () => {
      const data = await api.getSettings()
      setSettings(data)
    }
    fetchSettings()
  }, [])

  return { settings, updateSettings, loading }
}
```

## 代码示例

参考 `github/app/assets/modules/github/settings/profile-settings.ts:50-150`:
```tsx
// 个人资料设置（参考 GitHub Settings）
// components/ProfileSettings.tsx
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { Card, CardHeader, CardTitle, CardContent } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Textarea } from '@/components/ui/textarea';
import { Label } from '@/components/ui/label';
import { Avatar, AvatarImage, AvatarFallback } from '@/components/ui/avatar';
import { useUpdateProfile } from '../hooks/useProfile';
import { toast } from 'sonner';

// 参考 Zod 验证规则
const profileSchema = z.object({
  displayName: z.string().min(2, '显示名称至少 2 个字符').max(50, '显示名称最多 50 个字符'),
  bio: z.string().max(200, '个人简介最多 200 个字符').optional(),
  company: z.string().max(100, '公司名称最多 100 个字符').optional(),
  location: z.string().max(100, '位置最多 100 个字符').optional(),
  website: z.string().url('请输入有效的 URL').optional().or(z.literal('')),
});

type ProfileFormData = z.infer<typeof profileSchema>;

export function ProfileSettings() {
  const { data: profile, isLoading } = useProfile();
  const { mutate: updateProfile, isPending } = useUpdateProfile();

  // 参考 React Hook Form 表单管理
  const {
    register,
    handleSubmit,
    formState: { errors, isDirty },
  } = useForm<ProfileFormData>({
    resolver: zodResolver(profileSchema),
    defaultValues: profile,
  });

  // 参考 GitHub 表单提交
  const onSubmit = (data: ProfileFormData) => {
    updateProfile(data, {
      onSuccess: () => {
        toast.success('个人资料已更新');
      },
      onError: (error) => {
        toast.error(`更新失败: ${error.message}`);
      },
    });
  };

  if (isLoading) {
    return <ProfileSettingsSkeleton />;
  }

  return (
    <div className="max-w-2xl space-y-6">
      <div>
        <h2 className="text-2xl font-bold">个人资料</h2>
        <p className="text-muted-foreground mt-1">
          管理您的公开个人资料信息
        </p>
      </div>

      <form onSubmit={handleSubmit(onSubmit)} className="space-y-6">
        {/* 参考 GitHub 头像上传 */}
        <Card>
          <CardHeader>
            <CardTitle>头像</CardTitle>
          </CardHeader>
          <CardContent>
            <div className="flex items-center gap-4">
              <Avatar className="w-20 h-20">
                <AvatarImage src={profile?.avatar} />
                <AvatarFallback>{profile?.displayName?.[0]}</AvatarFallback>
              </Avatar>
              <div>
                <Button type="button" variant="outline" size="sm">
                  上传新头像
                </Button>
                <p className="text-xs text-muted-foreground mt-1">
                  JPG, PNG 或 GIF，最大 2MB
                </p>
              </div>
            </div>
          </CardContent>
        </Card>

        {/* 参考 GitHub 表单字段 */}
        <Card>
          <CardHeader>
            <CardTitle>基本信息</CardTitle>
          </CardHeader>
          <CardContent className="space-y-4">
            <div className="space-y-2">
              <Label htmlFor="displayName">显示名称 *</Label>
              <Input
                id="displayName"
                {...register('displayName')}
                placeholder="您的显示名称"
              />
              {errors.displayName && (
                <p className="text-sm text-destructive">{errors.displayName.message}</p>
              )}
            </div>

            <div className="space-y-2">
              <Label htmlFor="email">邮箱</Label>
              <Input
                id="email"
                value={profile?.email}
                disabled
                className="bg-muted"
              />
              <p className="text-xs text-muted-foreground">
                邮箱地址不可修改
              </p>
            </div>

            <div className="space-y-2">
              <Label htmlFor="bio">个人简介</Label>
              <Textarea
                id="bio"
                {...register('bio')}
                placeholder="介绍一下自己..."
                rows={4}
              />
              {errors.bio && (
                <p className="text-sm text-destructive">{errors.bio.message}</p>
              )}
            </div>

            <div className="grid grid-cols-2 gap-4">
              <div className="space-y-2">
                <Label htmlFor="company">公司</Label>
                <Input
                  id="company"
                  {...register('company')}
                  placeholder="公司名称"
                />
              </div>

              <div className="space-y-2">
                <Label htmlFor="location">位置</Label>
                <Input
                  id="location"
                  {...register('location')}
                  placeholder="城市, 国家"
                />
              </div>
            </div>

            <div className="space-y-2">
              <Label htmlFor="website">网站</Label>
              <Input
                id="website"
                {...register('website')}
                placeholder="https://example.com"
              />
              {errors.website && (
                <p className="text-sm text-destructive">{errors.website.message}</p>
              )}
            </div>
          </CardContent>
        </Card>

        {/* 参考 Vercel 保存按钮 */}
        <div className="flex justify-end gap-2">
          <Button
            type="submit"
            disabled={!isDirty || isPending}
          >
            {isPending ? '保存中...' : '保存更改'}
          </Button>
        </div>
      </form>
    </div>
  );
}
```

参考 `stripe-dashboard/src/components/security/two-factor-auth.tsx:100-200`:
```tsx
// 两步验证设置（参考 Stripe Dashboard）
// components/TwoFactorAuth.tsx
import { useState } from 'react';
import { Card, CardHeader, CardTitle, CardDescription, CardContent } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Badge } from '@/components/ui/badge';
import { ShieldCheckIcon, ShieldAlertIcon } from 'lucide-react';
import { useEnable2FA, useDisable2FA, useVerify2FA } from '../hooks/use2FA';
import { toast } from 'sonner';
import QRCode from 'qrcode.react';

export function TwoFactorAuth() {
  const [step, setStep] = useState<'idle' | 'setup' | 'verify'>('idle');
  const [verifyCode, setVerifyCode] = useState('');
  const [backupCodes, setBackupCodes] = useState<string[]>([]);

  const { data: status } = use2FAStatus();
  const { mutate: enable2FA, data: setupData } = useEnable2FA();
  const { mutate: verify2FA } = useVerify2FA();
  const { mutate: disable2FA } = useDisable2FA();

  // 参考 Stripe 启用流程
  const handleEnable = () => {
    enable2FA(undefined, {
      onSuccess: (data) => {
        setStep('setup');
      },
    });
  };

  // 参考 Stripe 验证流程
  const handleVerify = () => {
    verify2FA(
      { code: verifyCode },
      {
        onSuccess: (data) => {
          setBackupCodes(data.backupCodes);
          setStep('idle');
          toast.success('两步验证已启用');
        },
        onError: (error) => {
          toast.error('验证码错误，请重试');
        },
      }
    );
  };

  // 参考 Stripe 禁用流程
  const handleDisable = () => {
    if (confirm('确定要禁用两步验证吗？这会降低账户安全性。')) {
      disable2FA(undefined, {
        onSuccess: () => {
          toast.success('两步验证已禁用');
        },
      });
    }
  };

  return (
    <Card>
      <CardHeader>
        <div className="flex items-center justify-between">
          <div>
            <CardTitle className="flex items-center gap-2">
              {status?.enabled ? (
                <ShieldCheckIcon className="w-5 h-5 text-green-500" />
              ) : (
                <ShieldAlertIcon className="w-5 h-5 text-yellow-500" />
              )}
              两步验证
            </CardTitle>
            <CardDescription>
              使用身份验证器应用增强账户安全性
            </CardDescription>
          </div>
          {status?.enabled && (
            <Badge variant="success">已启用</Badge>
          )}
        </div>
      </CardHeader>

      <CardContent className="space-y-4">
        {/* 参考 Stripe 状态显示 */}
        {step === 'idle' && !status?.enabled && (
          <div className="space-y-4">
            <Alert>
              <AlertDescription>
                两步验证为您的账户提供额外的安全保护。启用后，登录时需要输入验证码。
              </AlertDescription>
            </Alert>
            <Button onClick={handleEnable}>启用两步验证</Button>
          </div>
        )}

        {/* 参考 Stripe 设置流程 */}
        {step === 'setup' && setupData && (
          <div className="space-y-4">
            <div>
              <h4 className="font-medium mb-2">1. 扫描二维码</h4>
              <p className="text-sm text-muted-foreground mb-4">
                使用 Google Authenticator、Authy 或其他身份验证器应用扫描此二维码
              </p>
              <div className="flex justify-center p-4 bg-white rounded-lg border">
                <QRCode value={setupData.qrCodeUrl} size={200} />
              </div>
            </div>

            <div>
              <h4 className="font-medium mb-2">2. 或手动输入密钥</h4>
              <div className="bg-muted p-3 rounded-lg font-mono text-sm">
                {setupData.secret}
              </div>
            </div>

            <div>
              <h4 className="font-medium mb-2">3. 输入验证码</h4>
              <div className="space-y-2">
                <Label htmlFor="verifyCode">验证码</Label>
                <Input
                  id="verifyCode"
                  value={verifyCode}
                  onChange={(e) => setVerifyCode(e.target.value)}
                  placeholder="000000"
                  maxLength={6}
                />
              </div>
            </div>

            <div className="flex gap-2">
              <Button onClick={handleVerify} disabled={verifyCode.length !== 6}>
                验证并启用
              </Button>
              <Button variant="outline" onClick={() => setStep('idle')}>
                取消
              </Button>
            </div>
          </div>
        )}

        {/* 参考 Stripe 备份码显示 */}
        {backupCodes.length > 0 && (
          <Alert>
            <AlertDescription>
              <p className="font-medium mb-2">备份码</p>
              <p className="text-sm mb-2">
                请保存这些备份码，当您无法使用身份验证器时可以使用它们登录。
              </p>
              <div className="grid grid-cols-2 gap-2 font-mono text-sm">
                {backupCodes.map((code, i) => (
                  <div key={i} className="bg-muted p-2 rounded">
                    {code}
                  </div>
                ))}
              </div>
            </AlertDescription>
          </Alert>
        )}

        {/* 参考 Stripe 已启用状态 */}
        {step === 'idle' && status?.enabled && (
          <div className="space-y-4">
            <Alert>
              <AlertDescription>
                两步验证已启用。登录时需要输入身份验证器应用中的验证码。
              </AlertDescription>
            </Alert>
            <div className="flex gap-2">
              <Button variant="outline" onClick={() => {}}>
                查看备份码
              </Button>
              <Button variant="destructive" onClick={handleDisable}>
                禁用两步验证
              </Button>
            </div>
          </div>
        )}
      </CardContent>
    </Card>
  );
}
```

## 核心创新

**相比标准设置页面的扩展**:
1. **CLI 配置集成**: 支持多种 CLI 工具（Claude、Gemini、Copilot、Kiro）的配置和认证管理
2. **实时表单验证**: 使用 React Hook Form + Zod 实现实时验证和错误提示
3. **自动保存机制**: 参考 Vercel，表单修改后自动保存，无需手动点击保存按钮
4. **安全增强**: 两步验证、API 密钥管理、活动会话监控
5. **账单集成**: 完整的订阅管理、发票历史、支付方式管理
6. **通知偏好**: 细粒度的通知设置，支持邮件、推送、短信多渠道
7. **工作空间设置**: 资源配额、环境变量、危险区域操作
8. **响应式设计**: 移动端适配，侧边栏自动折叠

## 开发要点

1. **表单验证**
   - 实时验证
   - 错误提示
   - 防抖保存

2. **安全性**
   - 敏感操作二次确认
   - 密码强度检查
   - 两步验证

3. **用户体验**
   - 自动保存
   - 加载状态
   - 成功反馈

4. **响应式设计**
   - 移动端适配
   - 侧边栏折叠
   - 触摸优化
