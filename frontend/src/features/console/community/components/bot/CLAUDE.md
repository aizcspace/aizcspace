# Bot - Bot 账户管理组件

> 版本: v1.0 | 更新: 2026-03-29 | 参考: Mattermost Bot Accounts

## 模块概述

Bot 组件用于管理团队的 Bot 账户，支持创建、配置和删除不同类型的 Bot。

**Bot 类型**:
- 🤖 **内部 Bot** - 系统内置的自动化 Bot
- 🌐 **Webhook Bot** - 接收外部 Webhook 并转发到频道
- ⌨️ **命令 Bot** - 响应斜杠命令
- 🧠 **AI Agent** - 集成 AI Agent，智能回复

---

## 组件结构

```
bot/
├── CLAUDE.md           # 本文档
├── BotList.tsx        # Bot 列表和管理
└── BotCreateForm.tsx  # Bot 创建表单
```

---

## BotList - Bot 列表

### Props

```typescript
interface BotListProps {
  className?: string;
}
```

### 功能

- 📋 **Bot 列表** - 显示团队下所有 Bot
- 🔘 **Bot 类型图标** - 区分不同类型的 Bot
- 🔑 **Token 管理** - 生成/复制 Bot Access Token
- ⚙️ **Bot 配置** - 跳转配置页面
- 🗑️ **删除 Bot** - 删除确认弹窗

### Bot 类型配置

```typescript
const botTypeIcons = {
  internal: Bot,           // 内部 Bot
  webhook: Webhook,       // Webhook
  slash_command: Terminal,   // 斜杠命令
  ai_agent: Cpu,           // AI Agent
};

const botTypeColors = {
  internal: 'bg-blue-500/20 text-blue-400',
  webhook: 'bg-green-500/20 text-green-400',
  slash_command: 'bg-yellow-500/20 text-yellow-400',
  ai_agent: 'bg-purple-500/20 text-purple-400',
};
```

---

## BotCreateForm - Bot 创建表单

### Props

```typescript
interface BotCreateFormProps {
  onSuccess?: (bot: Bot) => void;
  onCancel?: () => void;
}
```

### 功能

- 📝 **基本信息** - Bot 名称、描述
- 🎯 **Bot 类型** - 四种类型选择
- 🔗 **关联频道** - Bot 默认发送频道
- 🤖 **AI Agent 关联** - 选择关联的 AIZC Agent
- 🎯 **技能配置** - Bot 可用技能列表

### 创建表单字段

```typescript
interface BotFormData {
  username: string;           // Bot 用户名
  displayName: string;       // 显示名称
  description: string;       // 描述
  type: BotType;             // Bot 类型
  defaultChannelId?: string;  // 默认频道
  aiAgentId?: string;       // AI Agent ID
  skills?: string[];         // 技能列表
}

type BotType = 'internal' | 'webhook' | 'slash_command' | 'ai_agent';
```

---

## API 对接

### API 调用

```typescript
// 获取 Bot 列表
communityApi.bot.getBots(teamId: string): Promise<Bot[]>

// 创建 Bot
communityApi.bot.createBot(data: Partial<Bot>): Promise<Bot>

// 更新 Bot
communityApi.bot.updateBot(botId: string, data: Partial<Bot>): Promise<Bot>

// 删除 Bot
communityApi.bot.deleteBot(botId: string): Promise<void>

// 生成 Token
communityApi.bot.regenerateToken(botId: string): Promise<{ token: string }>
```

---

## Bot 类型说明

### 1. 内部 Bot (internal)

用于系统内置的自动化任务：
- 欢迎消息
- 自动回复
- 定时任务

### 2. Webhook Bot

接收外部 HTTP POST 请求，转发到频道：
- CI/CD 通知
- 监控告警
- 第三方集成

### 3. 斜杠命令 Bot (slash_command)

响应 `/` 开头的命令：
- `/deploy` - 部署命令
- `/status` - 状态查询
- `/help` - 帮助信息

### 4. AI Agent Bot

集成 AIZC Agent 的智能 Bot：
- 自动理解上下文
- 智能问答
- 工作流触发

---

## 使用示例

```tsx
import { BotList, BotCreateForm } from './components/bot';

function BotManagementPage() {
  const [isCreateOpen, setIsCreateOpen] = useState(false);

  return (
    <div>
      <BotList />
      
      <Dialog open={isCreateOpen} onOpenChange={setIsCreateOpen}>
        <DialogContent>
          <BotCreateForm
            onSuccess={(bot) => {
              toast.success(`Bot ${bot.displayName} 创建成功`);
              setIsCreateOpen(false);
            }}
            onCancel={() => setIsCreateOpen(false)}
          />
        </DialogContent>
      </Dialog>
    </div>
  );
}
```

---

## 相关文件

| 文件 | 说明 |
|------|------|
| `BotList.tsx` | Bot 列表组件 |
| `BotCreateForm.tsx` | 创建表单 |
| `index.ts` | 导出 |
| `../../services/communityApi.ts` | API |
| `../../store/communityStore.ts` | 状态管理 |

---

**最后更新**: 2026-03-29
**维护者**: GAAS Platform Frontend Team
**版本**: v1.0.0
