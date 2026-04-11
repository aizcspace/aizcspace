# Chat 组件设计文档

## 目录职责

存放对话相关的 UI 组件，包括聊天框、消息气泡、输入框、工具调用日志等。这些组件构成 AIZC 的 AI 对话界面。

## 文件结构

```
chat/
├── ChatBox.tsx           # 聊天框容器
├── ChatMessage.tsx       # 消息气泡组件
├── ChatInput.tsx         # 输入框组件
├── ToolCallLog.tsx       # 工具调用日志
├── ChatOptions.tsx       # 聊天选项面板
├── MessageList.tsx       # 消息列表
├── TypingIndicator.tsx   # 输入中指示器
├── ChatHistory.tsx       # 聊天历史侧边栏
└── index.ts              # 统一导出
```

---

## 组件设计

### 1. ChatBox - 聊天框容器

**功能描述**: 聊天界面主容器，整合消息列表、输入框和选项面板。

**设计草案**:

```typescript
// ChatBox.tsx 设计草案

import { useState, useRef, useEffect } from 'react';
import { MessageList } from './MessageList';
import { ChatInput } from './ChatInput';
import { ChatOptions } from './ChatOptions';
import { ToolCallLog } from './ToolCallLog';

interface ChatBoxProps {
  sessionId?: string;
  className?: string;
}

/**
 * 聊天框容器组件
 *
 * 布局结构:
 * ┌─────────────────────────────────────────┐
 * │  ┌──────────────┐  ┌─────────────────┐ │
 * │  │  ChatHistory │  │   MessageList   │ │
 * │  │  (optional)  │  │                 │ │
 * │  │              │  │  ┌───────────┐  │ │
 * │  │              │  │  │ ChatMessage│ │ │
 * │  │              │  │  │ ChatMessage│ │ │
 * │  │              │  │  │    ...     │ │ │
 * │  │              │  │  └───────────┘  │ │
 * │  │              │  ├─────────────────┤ │
 * │  │              │  │  ToolCallLog    │ │
 * │  │              │  │  (optional)     │ │
 * │  │              │  ├─────────────────┤ │
 * │  │              │  │   ChatInput     │ │
 * │  └──────────────┘  └─────────────────┘ │
 * └─────────────────────────────────────────┘
 */
export function ChatBox({ sessionId, className }: ChatBoxProps) {
  // 从 store 获取状态
  const { messages, isLoading, toolCalls, options } = useChatStore();
  const { sendMessage } = useChat();

  // 自动滚动到底部
  const messagesEndRef = useRef<HTMLDivElement>(null);
  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, [messages]);

  const handleSend = async (content: string) => {
    await sendMessage({
      message: content,
      session_id: sessionId,
      ...options,
    });
  };

  return (
    <div className={cn('flex flex-col h-full bg-white rounded-lg border', className)}>
      {/* 消息列表 */}
      <div className="flex-1 overflow-y-auto p-4 space-y-4">
        {messages.length === 0 ? (
          <EmptyChatState />
        ) : (
          <>
            <MessageList messages={messages} />
            {isLoading && <TypingIndicator />}
            <div ref={messagesEndRef} />
          </>
        )}
      </div>

      {/* 工具调用日志 */}
      {toolCalls.length > 0 && <ToolCallLog toolCalls={toolCalls} />}

      {/* 输入区域 */}
      <div className="border-t p-4">
        <ChatOptions />
        <ChatInput onSend={handleSend} disabled={isLoading} />
      </div>
    </div>
  );
}

// 空聊天状态
function EmptyChatState() {
  return (
    <div className="flex flex-col items-center justify-center h-full text-gray-500">
      <MessageSquare className="h-12 w-12 mb-4 text-gray-300" />
      <p className="text-lg font-medium">开始对话</p>
      <p className="text-sm">输入消息与 AI 助手开始对话</p>
    </div>
  );
}
```

**样式规范**:
- 背景色: `bg-white`
- 边框: `border border-gray-200 rounded-lg`
- 消息区域内边距: `p-4`
- 输入区域边框: `border-t border-gray-200`

---

### 2. ChatMessage - 消息气泡

**功能描述**: 显示单条聊天消息，支持用户/助手不同样式。

**设计草案**:

```typescript
// ChatMessage.tsx 设计草案

import { User, Bot, Copy, Check } from 'lucide-react';
import { Prism as SyntaxHighlighter } from 'react-syntax-highlighter';

interface ChatMessageProps {
  message: ChatMessage;
  showCopy?: boolean;
}

/**
 * 消息气泡组件
 *
 * 用户消息:
 * ┌─────────────────────────────┐
 * │ 用户名                 头像 │
 * │ ┌─────────────────────────┐ │
 * │ │ 用户输入的消息内容      │ │
 * │ └─────────────────────────┘ │
 * │                    时间戳   │
 * └─────────────────────────────┘
 *
 * 助手消息:
 * ┌─────────────────────────────┐
 * │ 头像  AI 助手               │
 * │ ┌─────────────────────────┐ │
 * │ │ 助手回复的内容          │ │
 * │ │ 支持 Markdown 渲染      │ │
 * │ └─────────────────────────┘ │
 * │ [复制]              时间戳  │
 * └─────────────────────────────┘
 */
export function ChatMessage({ message, showCopy = true }: ChatMessageProps) {
  const isUser = message.role === 'user';
  const [copied, setCopied] = useState(false);

  const handleCopy = async () => {
    await navigator.clipboard.writeText(message.text);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };

  return (
    <div
      className={cn(
        'flex gap-3',
        isUser ? 'flex-row-reverse' : 'flex-row'
      )}
    >
      {/* 头像 */}
      <div className="flex-shrink-0">
        <div
          className={cn(
            'h-8 w-8 rounded-full flex items-center justify-center',
            isUser ? 'bg-blue-100' : 'bg-green-100'
          )}
        >
          {isUser ? (
            <User className="h-4 w-4 text-blue-600" />
          ) : (
            <Bot className="h-4 w-4 text-green-600" />
          )}
        </div>
      </div>

      {/* 消息内容 */}
      <div className={cn('flex flex-col max-w-[80%]', isUser && 'items-end')}>
        {/* 发送者名称 */}
        <span className="text-xs text-gray-500 mb-1">
          {isUser ? '你' : 'AI 助手'}
        </span>

        {/* 消息气泡 */}
        <div
          className={cn(
            'rounded-lg px-4 py-2',
            isUser
              ? 'bg-blue-500 text-white'
              : 'bg-gray-100 text-gray-900'
          )}
        >
          <MarkdownContent content={message.text} />
        </div>

        {/* 元数据行 */}
        <div className="flex items-center gap-2 mt-1">
          {!isUser && showCopy && (
            <button
              onClick={handleCopy}
              className="text-xs text-gray-400 hover:text-gray-600 flex items-center gap-1"
            >
              {copied ? (
                <>
                  <Check className="h-3 w-3" /> 已复制
                </>
              ) : (
                <>
                  <Copy className="h-3 w-3" /> 复制
                </>
              )}
            </button>
          )}
          {message.metadata?.model && (
            <span className="text-xs text-gray-400">
              {message.metadata.model}
            </span>
          )}
          <span className="text-xs text-gray-400">
            {formatTime(message.timestamp)}
          </span>
        </div>
      </div>
    </div>
  );
}

// Markdown 渲染组件
function MarkdownContent({ content }: { content: string }) {
  return (
    <ReactMarkdown
      components={{
        code({ node, inline, className, children, ...props }: any) {
          const match = /language-(\w+)/.exec(className || '');
          return !inline && match ? (
            <SyntaxHighlighter
              language={match[1]}
              PreTag="div"
              {...props}
            >
              {String(children).replace(/\n$/, '')}
            </SyntaxHighlighter>
          ) : (
            <code className={className} {...props}>
              {children}
            </code>
          );
        },
      }}
    >
      {content}
    </ReactMarkdown>
  );
}
```

**样式规范**:
- 用户消息: `bg-blue-500 text-white rounded-lg`
- 助手消息: `bg-gray-100 text-gray-900 rounded-lg`
- 最大宽度: `max-w-[80%]`
- 头像大小: `h-8 w-8 rounded-full`
- 间距: `gap-3`

---

### 3. ChatInput - 输入框组件

**功能描述**: 消息输入框，支持多行输入、快捷键发送。

**设计草案**:

```typescript
// ChatInput.tsx 设计草案

import { Send, Paperclip, Mic } from 'lucide-react';
import { Textarea } from '@/components/ui/textarea';
import { Button } from '@/components/ui/button';

interface ChatInputProps {
  onSend: (message: string) => void;
  disabled?: boolean;
  placeholder?: string;
}

/**
 * 聊天输入框组件
 *
 * 布局结构:
 * ┌─────────────────────────────────────────┐
 * │ [📎]  ┌─────────────────────────────┐   │
 * │ [🎤]  │ 输入消息...                  │   │
 * │       │ 支持 Shift+Enter 换行        │   │
 * │       └─────────────────────────────┘   │
 * │                      [发送]             │
 * └─────────────────────────────────────────┘
 */
export function ChatInput({
  onSend,
  disabled = false,
  placeholder = '输入消息...',
}: ChatInputProps) {
  const [content, setContent] = useState('');
  const textareaRef = useRef<HTMLTextAreaElement>(null);

  const handleSend = () => {
    if (!content.trim() || disabled) return;
    onSend(content.trim());
    setContent('');
    // 重置高度
    if (textareaRef.current) {
      textareaRef.current.style.height = 'auto';
    }
  };

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault();
      handleSend();
    }
  };

  // 自动调整高度
  const handleInput = (e: React.FormEvent<HTMLTextAreaElement>) => {
    const target = e.currentTarget;
    target.style.height = 'auto';
    target.style.height = `${Math.min(target.scrollHeight, 200)}px`;
  };

  return (
    <div className="flex items-end gap-2">
      {/* 附件按钮 */}
      <Button
        variant="ghost"
        size="icon"
        className="flex-shrink-0"
        disabled={disabled}
      >
        <Paperclip className="h-5 w-5" />
      </Button>

      {/* 输入框 */}
      <div className="flex-1 relative">
        <Textarea
          ref={textareaRef}
          value={content}
          onChange={(e) => setContent(e.target.value)}
          onKeyDown={handleKeyDown}
          onInput={handleInput}
          placeholder={placeholder}
          disabled={disabled}
          className="min-h-[44px] max-h-[200px] resize-none pr-12"
          rows={1}
        />

        {/* 语音按钮 */}
        <Button
          variant="ghost"
          size="icon"
          className="absolute right-2 bottom-1.5 h-8 w-8"
          disabled={disabled}
        >
          <Mic className="h-4 w-4" />
        </Button>
      </div>

      {/* 发送按钮 */}
      <Button
        onClick={handleSend}
        disabled={disabled || !content.trim()}
        className="flex-shrink-0"
      >
        <Send className="h-4 w-4 mr-2" />
        发送
      </Button>
    </div>
  );
}
```

**快捷键**:
| 快捷键 | 功能 |
|--------|------|
| Enter | 发送消息 |
| Shift + Enter | 换行 |
| Ctrl/Cmd + Enter | 发送消息 (备选) |

**样式规范**:
- 最小高度: `min-h-[44px]`
- 最大高度: `max-h-[200px]`
- 禁用调整大小: `resize-none`

---

### 4. ToolCallLog - 工具调用日志

**功能描述**: 显示 AI 工具调用的详细日志。

**设计草案**:

```typescript
// ToolCallLog.tsx 设计草案

import {
  Terminal,
  ChevronDown,
  ChevronUp,
  Clock,
  CheckCircle,
  XCircle,
} from 'lucide-react';
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible';

interface ToolCallLogProps {
  toolCalls: ToolCall[];
  defaultExpanded?: boolean;
}

/**
 * 工具调用日志组件
 *
 * 布局结构:
 * ┌─────────────────────────────────────────┐
 * │ 🔧 工具调用 (3)                  [展开] │
 * ├─────────────────────────────────────────┤
 * │ ┌─ read_file                          │ │
 * │ │ 状态: ✅ 完成 (1.2s)                │ │
 * │ │ 参数: {"path": "/src/app.ts"}       │ │
 * │ │ 结果: {...}                         │ │
 * │ └─                                    │ │
 * │ ┌─ grep_search                        │ │
 * │ │ 状态: ❌ 失败 (0.5s)                │ │
 * │ │ 参数: {"pattern": "TODO"}           │ │
 * │ │ 错误: Pattern not found             │ │
 * │ └─                                    │ │
 * └─────────────────────────────────────────┘
 */
export function ToolCallLog({
  toolCalls,
  defaultExpanded = true,
}: ToolCallLogProps) {
  const [isOpen, setIsOpen] = useState(defaultExpanded);

  if (toolCalls.length === 0) return null;

  return (
    <Collapsible open={isOpen} onOpenChange={setIsOpen}>
      <div className="border-t bg-gray-50">
        {/* 标题栏 */}
        <CollapsibleTrigger asChild>
          <button className="w-full flex items-center justify-between px-4 py-2 hover:bg-gray-100">
            <div className="flex items-center gap-2">
              <Terminal className="h-4 w-4 text-gray-500" />
              <span className="text-sm font-medium">
                工具调用 ({toolCalls.length})
              </span>
            </div>
            {isOpen ? (
              <ChevronUp className="h-4 w-4" />
            ) : (
              <ChevronDown className="h-4 w-4" />
            )}
          </button>
        </CollapsibleTrigger>

        {/* 工具调用列表 */}
        <CollapsibleContent>
          <div className="px-4 pb-4 space-y-2">
            {toolCalls.map((call) => (
              <ToolCallItem key={call.id} toolCall={call} />
            ))}
          </div>
        </CollapsibleContent>
      </div>
    </Collapsible>
  );
}

// 单个工具调用项
function ToolCallItem({ toolCall }: { toolCall: ToolCall }) {
  const [showDetails, setShowDetails] = useState(false);

  const isSuccess = !toolCall.error;
  const duration = toolCall.executionTime
    ? `${(toolCall.executionTime / 1000).toFixed(1)}s`
    : null;

  return (
    <div className="border rounded bg-white">
      {/* 标题行 */}
      <button
        onClick={() => setShowDetails(!showDetails)}
        className="w-full flex items-center justify-between px-3 py-2"
      >
        <div className="flex items-center gap-2">
          {isSuccess ? (
            <CheckCircle className="h-4 w-4 text-green-500" />
          ) : (
            <XCircle className="h-4 w-4 text-red-500" />
          )}
          <span className="text-sm font-medium">{toolCall.name}</span>
        </div>
        <div className="flex items-center gap-2 text-xs text-gray-500">
          {duration && (
            <span className="flex items-center gap-1">
              <Clock className="h-3 w-3" />
              {duration}
            </span>
          )}
          {showDetails ? (
            <ChevronUp className="h-3 w-3" />
          ) : (
            <ChevronDown className="h-3 w-3" />
          )}
        </div>
      </button>

      {/* 详情 */}
      {showDetails && (
        <div className="px-3 pb-3 border-t bg-gray-50">
          {/* 参数 */}
          <div className="mt-2">
            <span className="text-xs font-medium text-gray-500">参数:</span>
            <pre className="mt-1 text-xs bg-gray-100 p-2 rounded overflow-x-auto">
              {JSON.stringify(toolCall.arguments, null, 2)}
            </pre>
          </div>

          {/* 结果或错误 */}
          <div className="mt-2">
            <span className="text-xs font-medium text-gray-500">
              {isSuccess ? '结果:' : '错误:'}
            </span>
            <pre
              className={cn(
                'mt-1 text-xs p-2 rounded overflow-x-auto',
                isSuccess ? 'bg-green-50' : 'bg-red-50 text-red-600'
              )}
            >
              {isSuccess
                ? JSON.stringify(toolCall.result, null, 2)
                : toolCall.error}
            </pre>
          </div>
        </div>
      )}
    </div>
  );
}
```

**样式规范**:
- 背景色: `bg-gray-50`
- 工具项边框: `border rounded bg-white`
- 成功状态: `text-green-500`
- 失败状态: `text-red-500`
- 代码块: `bg-gray-100 p-2 rounded`

---

### 5. ChatOptions - 聊天选项面板

**功能描述**: 对话选项配置面板，包括 RAG、混合检索、模型选择等。

**设计草案**:

```typescript
// ChatOptions.tsx 设计草案

import { Settings, BookOpen, Workflow, Cpu } from 'lucide-react';
import { Switch } from '@/components/ui/switch';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';

interface ChatOptionsProps {
  className?: string;
}

/**
 * 聊天选项面板
 *
 * 布局结构:
 * ┌─────────────────────────────────────────┐
 * │ [模型选择 ▼] [温度 ▼] [Max Tokens ▼]   │
 * │                                         │
 * │ [开关] 启用 RAG 检索                   │
 * │ [开关] 启用混合检索 (语义+全文)        │
 * │ [开关] 自动调用工具                    │
 * └─────────────────────────────────────────┘
 */
export function ChatOptions({ className }: ChatOptionsProps) {
  const { options, updateOptions } = useChatStore();

  return (
    <div className={cn('flex flex-wrap items-center gap-4 mb-3', className)}>
      {/* 模型选择 */}
      <div className="flex items-center gap-2">
        <Cpu className="h-4 w-4 text-gray-500" />
        <Select
          value={options.model}
          onValueChange={(value) => updateOptions({ model: value })}
        >
          <SelectTrigger className="w-[140px] h-8">
            <SelectValue placeholder="选择模型" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="claude-3-opus">Claude 3 Opus</SelectItem>
            <SelectItem value="claude-3-sonnet">Claude 3 Sonnet</SelectItem>
            <SelectItem value="gpt-4">GPT-4</SelectItem>
            <SelectItem value="gpt-3.5">GPT-3.5</SelectItem>
          </SelectContent>
        </Select>
      </div>

      {/* RAG 开关 */}
      <div className="flex items-center gap-2">
        <BookOpen className="h-4 w-4 text-gray-500" />
        <Switch
          checked={options.useRag}
          onCheckedChange={(checked) => updateOptions({ useRag: checked })}
        />
        <span className="text-sm text-gray-600">RAG</span>
      </div>

      {/* 混合检索开关 */}
      <div className="flex items-center gap-2">
        <Workflow className="h-4 w-4 text-gray-500" />
        <Switch
          checked={options.useHybrid}
          onCheckedChange={(checked) => updateOptions({ useHybrid: checked })}
        />
        <span className="text-sm text-gray-600">混合检索</span>
      </div>

      {/* 自动工具开关 */}
      <div className="flex items-center gap-2">
        <Settings className="h-4 w-4 text-gray-500" />
        <Switch
          checked={options.autoCallTools}
          onCheckedChange={(checked) =>
            updateOptions({ autoCallTools: checked })
          }
        />
        <span className="text-sm text-gray-600">自动工具</span>
      </div>
    </div>
  );
}
```

---

### 6. 其他组件

```typescript
// TypingIndicator.tsx - 输入中指示器
export function TypingIndicator() {
  return (
    <div className="flex items-center gap-2 text-gray-500">
      <div className="flex gap-1">
        <span className="animate-bounce">.</span>
        <span className="animate-bounce" style={{ animationDelay: '0.2s' }}>
          .
        </span>
        <span className="animate-bounce" style={{ animationDelay: '0.4s' }}>
          .
        </span>
      </div>
      <span className="text-sm">AI 正在思考...</span>
    </div>
  );
}

// MessageList.tsx - 消息列表
interface MessageListProps {
  messages: ChatMessage[];
}

export function MessageList({ messages }: MessageListProps) {
  return (
    <div className="space-y-4">
      {messages.map((message, index) => (
        <ChatMessage
          key={message.id || index}
          message={message}
        />
      ))}
    </div>
  );
}

// ChatHistory.tsx - 聊天历史侧边栏
interface ChatHistoryProps {
  sessions: ChatSession[];
  currentSessionId?: string;
  onSelect: (sessionId: string) => void;
  onDelete: (sessionId: string) => void;
}

export function ChatHistory({
  sessions,
  currentSessionId,
  onSelect,
  onDelete,
}: ChatHistoryProps) {
  return (
    <div className="w-60 border-r bg-gray-50 p-4">
      <h3 className="font-medium mb-4">对话历史</h3>
      <div className="space-y-2">
        {sessions.map((session) => (
          <div
            key={session.id}
            onClick={() => onSelect(session.id)}
            className={cn(
              'p-2 rounded cursor-pointer',
              currentSessionId === session.id
                ? 'bg-blue-50 text-blue-600'
                : 'hover:bg-gray-100'
            )}
          >
            <p className="font-medium truncate">{session.title}</p>
            <p className="text-xs text-gray-500">
              {formatTime(session.updated_at)}
            </p>
          </div>
        ))}
      </div>
    </div>
  );
}
```

---

## 统一导出 (index.ts)

```typescript
// index.ts 设计草案

export { ChatBox } from './ChatBox';
export { ChatMessage } from './ChatMessage';
export { ChatInput } from './ChatInput';
export { ToolCallLog } from './ToolCallLog';
export { ChatOptions } from './ChatOptions';
export { MessageList } from './MessageList';
export { TypingIndicator } from './TypingIndicator';
export { ChatHistory } from './ChatHistory';

// 类型导出
export type { ChatBoxProps } from './ChatBox';
export type { ChatMessageProps } from './ChatMessage';
export type { ChatInputProps } from './ChatInput';
export type { ToolCallLogProps } from './ToolCallLog';
export type { ChatOptionsProps } from './ChatOptions';
```

---

## 依赖说明

### 必需依赖

```json
{
  "dependencies": {
    "react-markdown": "^9.0.0",
    "react-syntax-highlighter": "^15.5.0",
    "lucide-react": "latest"
  }
}
```

### shadcn/ui 组件

- `textarea`
- `button`
- `switch`
- `select`
- `collapsible`

---

## 使用示例

### 基础用法

```tsx
import { ChatBox } from '@/features/aizc/components/chat';

function ChatPage() {
  return (
    <div className="h-[calc(100vh-200px)]">
      <ChatBox />
    </div>
  );
}
```

### 带历史记录

```tsx
import { ChatBox, ChatHistory } from '@/features/aizc/components/chat';

function ChatPageWithHistory() {
  const { sessions, currentSessionId, setCurrentSession } = useChatStore();

  return (
    <div className="flex h-[calc(100vh-200px)]">
      <ChatHistory
        sessions={sessions}
        currentSessionId={currentSessionId}
        onSelect={setCurrentSession}
        onDelete={(id) => console.log('Delete', id)}
      />
      <ChatBox sessionId={currentSessionId} className="flex-1" />
    </div>
  );
}
```

---

## 注意事项

1. **消息渲染**: 使用 react-markdown 安全渲染 AI 返回的 Markdown
2. **代码高亮**: 支持代码块语法高亮
3. **自动滚动**: 新消息自动滚动到底部
4. **XSS 防护**: Markdown 渲染时过滤危险内容
5. **性能优化**: 大数据量时使用虚拟滚动

---

**维护者**: GAAS Platform Team
**最后更新**: 2026-03-20
