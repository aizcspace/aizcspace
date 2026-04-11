# Pages 页面设计文档

## 目录职责

存放 AIZC 模块的页面组件，每个页面对应一个路由。页面组件负责组合业务组件、处理页面级状态和调用 API。

## 文件结构

```
pages/
├── OverviewPage.tsx        # 概览/任务监控页面
├── ChatPage.tsx            # AI 对话页面
├── AgentsPage.tsx          # Agent 管理页面
├── WorkflowsPage.tsx       # 工作流管理页面
├── WorkflowEditorPage.tsx  # 工作流编辑页面
├── KnowledgePage.tsx       # 知识库页面
├── SkillsPage.tsx          # 技能管理页面
├── SettingsPage.tsx        # 设置页面
└── index.ts                # 统一导出
```

---

## 页面设计

### 1. OverviewPage - 概览页面

**功能描述**: AIZC 首页，展示系统状态、运行中任务和任务历史。

**设计草案**:

```typescript
// OverviewPage.tsx 设计草案

import { useEffect } from 'react';
import { TaskCard } from '../components/tasks/TaskCard';
import { TaskTable } from '../components/tasks/TaskTable';
import { StatusBanner } from '../components/layout/StatusBanner';
import { useTasks } from '../hooks/useTasks';
import { useAizcStore } from '../store/aizcStore';

/**
 * 概览页面
 *
 * 布局结构:
 * ┌─────────────────────────────────────────┐
 * │ 系统状态横幅 (如果有警告/错误)           │
 * ├─────────────────────────────────────────┤
 * │ 运行中任务                              │
 * │ ┌──────────┐ ┌──────────┐ ┌──────────┐ │
 * │ │ TaskCard │ │ TaskCard │ │ TaskCard │ │
 * │ └──────────┘ └──────────┘ └──────────┘ │
 * ├─────────────────────────────────────────┤
 * │ 任务历史                                │
 * │ ┌─────────────────────────────────────┐ │
 * │ │ TaskTable                           │ │
 * │ └─────────────────────────────────────┘ │
 * └─────────────────────────────────────────┘
 */
export default function OverviewPage() {
  const { systemStatus } = useAizcStore();
  const {
    backgroundTasks,
    taskHistory,
    loading,
    refresh,
    cancelTask,
  } = useTasks();

  // 自动刷新
  useEffect(() => {
    const interval = setInterval(refresh, 5000);
    return () => clearInterval(interval);
  }, [refresh]);

  return (
    <div className="space-y-6">
      {/* 页面标题 */}
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-bold">概览</h1>
        <Button onClick={refresh} variant="outline">
          <RefreshCw className={cn('h-4 w-4 mr-2', loading && 'animate-spin')} />
          刷新
        </Button>
      </div>

      {/* 状态横幅 */}
      {systemStatus?.status === 'degraded' && (
        <StatusBanner
          status={{
            type: 'warning',
            title: '系统性能下降',
            message: '部分服务响应缓慢，请稍后重试',
            visible: true,
            dismissible: true,
          }}
        />
      )}

      {/* 运行中任务 */}
      <section>
        <h2 className="text-lg font-semibold mb-4">运行中任务</h2>
        {backgroundTasks.filter((t) => t.status === 'running').length === 0 ? (
          <EmptyState
            icon={CheckCircle}
            title="没有运行中的任务"
            description="所有任务已完成"
          />
        ) : (
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
            {backgroundTasks
              .filter((t) => t.status === 'running')
              .map((task) => (
                <TaskCard key={task.id} task={task} />
              ))}
          </div>
        )}
      </section>

      {/* 任务历史 */}
      <section>
        <h2 className="text-lg font-semibold mb-4">任务历史</h2>
        <TaskTable
          tasks={taskHistory}
          loading={loading}
          onRefresh={refresh}
          onCancel={cancelTask}
        />
      </section>
    </div>
  );
}
```

---

### 2. ChatPage - AI 对话页面

**功能描述**: 与 AIZC AI 助手对话的页面。

**设计草案**:

```typescript
// ChatPage.tsx 设计草案

import { ChatBox } from '../components/chat/ChatBox';
import { ChatHistory } from '../components/chat/ChatHistory';
import { useChat } from '../hooks/useChat';

/**
 * AI 对话页面
 *
 * 布局结构:
 * ┌─────────────────────────────────────────┐
 * │ AI 助手                           [新对话]│
 * ├─────────────────────────────────────────┤
 * │ ┌──────────┐ ┌────────────────────────┐ │
 * │ │ Chat     │ │                      │ │
 * │ │ History  │ │     ChatBox          │ │
 * │ │          │ │                      │ │
 * │ │ - 会话1  │ │     消息列表         │ │
 * │ │ - 会话2  │ │     输入框           │ │
 * │ │ - 会话3  │ │                      │ │
 * │ │          │ │                      │ │
 * │ └──────────┘ └────────────────────────┘ │
 * └─────────────────────────────────────────┘
 */
export default function ChatPage() {
  const {
    sessions,
    currentSessionId,
    setCurrentSession,
    createSession,
    messages,
    isLoading,
    sendMessage,
    toolCalls,
    options,
    updateOptions,
  } = useChat();

  return (
    <div className="h-[calc(100vh-140px)] flex flex-col">
      {/* 页面标题 */}
      <div className="flex items-center justify-between mb-4">
        <h1 className="text-2xl font-bold">AI 助手</h1>
        <Button onClick={createSession} variant="outline">
          <Plus className="h-4 w-4 mr-2" />
          新对话
        </Button>
      </div>

      {/* 聊天区域 */}
      <div className="flex-1 flex gap-4 min-h-0">
        {/* 历史会话列表 */}
        <ChatHistory
          sessions={sessions}
          currentSessionId={currentSessionId}
          onSelect={setCurrentSession}
          className="w-60 flex-shrink-0"
        />

        {/* 聊天框 */}
        <ChatBox
          sessionId={currentSessionId}
          messages={messages}
          isLoading={isLoading}
          toolCalls={toolCalls}
          options={options}
          onSend={sendMessage}
          onUpdateOptions={updateOptions}
          className="flex-1"
        />
      </div>
    </div>
  );
}
```

---

### 3. AgentsPage - Agent 管理页面

**功能描述**: 管理 AI Agent 实例的页面。

**设计草案**:

```typescript
// AgentsPage.tsx 设计草案

import { AgentList } from '../components/agents/AgentList';
import { AgentDetailModal } from '../components/agents/AgentDetailModal';
import { AgentCreateDialog } from '../components/agents/AgentCreateDialog';
import { useAgents } from '../hooks/useAgents';

/**
 * Agent 管理页面
 *
 * 布局结构:
 * ┌─────────────────────────────────────────┐
 * │ AI Agents                    [创建 Agent]│
 * ├─────────────────────────────────────────┤
 * │                                         │
 * │  ┌──────────┐ ┌──────────┐ ┌──────────┐ │
 * │  │ AgentCard│ │ AgentCard│ │ AgentCard│ │
 * │  └──────────┘ └──────────┘ └──────────┘ │
 * │  ┌──────────┐ ┌──────────┐              │
 * │  │ AgentCard│ │ AgentCard│              │
 * │  └──────────┘ └──────────┘              │
 * │                                         │
 * └─────────────────────────────────────────┘
 */
export default function AgentsPage() {
  const {
    agents,
    loading,
    createAgent,
    controlAgent,
  } = useAgents();

  const [selectedAgent, setSelectedAgent] = useState<Agent | null>(null);
  const [createOpen, setCreateOpen] = useState(false);

  return (
    <div className="space-y-6">
      {/* 页面标题 */}
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-bold">AI Agents</h1>
        <Button onClick={() => setCreateOpen(true)}>
          <Plus className="h-4 w-4 mr-2" />
          创建 Agent
        </Button>
      </div>

      {/* Agent 列表 */}
      <AgentList
        agents={agents}
        loading={loading}
        onSelect={setSelectedAgent}
        onControl={controlAgent}
      />

      {/* 详情弹窗 */}
      <AgentDetailModal
        agent={selectedAgent}
        open={!!selectedAgent}
        onClose={() => setSelectedAgent(null)}
      />

      {/* 创建对话框 */}
      <AgentCreateDialog
        open={createOpen}
        onClose={() => setCreateOpen(false)}
        onSubmit={createAgent}
      />
    </div>
  );
}
```

---

### 4. WorkflowsPage - 工作流管理页面

**功能描述**: 管理工作流的页面。

**设计草案**:

```typescript
// WorkflowsPage.tsx 设计草案

import { WorkflowList } from '../components/workflows/WorkflowList';
import { WorkflowRunHistory } from '../components/workflows/WorkflowRunHistory';
import { useWorkflows } from '../hooks/useWorkflows';

/**
 * 工作流管理页面
 */
export default function WorkflowsPage() {
  const {
    workflows,
    runs,
    loading,
    runWorkflow,
  } = useWorkflows();

  const navigate = useNavigate();

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-bold">工作流</h1>
        <Button onClick={() => navigate('/aizc/workflows/new')}>
          <Plus className="h-4 w-4 mr-2" />
          创建工作流
        </Button>
      </div>

      {/* 工作流列表 */}
      <WorkflowList
        workflows={workflows}
        loading={loading}
        onEdit={(wf) => navigate(`/aizc/workflows/${wf.name}`)}
        onRun={runWorkflow}
      />

      {/* 执行历史 */}
      <section>
        <h2 className="text-lg font-semibold mb-4">执行历史</h2>
        <WorkflowRunHistory runs={runs} />
      </section>
    </div>
  );
}
```

---

### 5. WorkflowEditorPage - 工作流编辑页面

**功能描述**: 可视化编辑工作流的页面。

**设计草案**:

```typescript
// WorkflowEditorPage.tsx 设计草案

import { WorkflowEditor } from '../components/workflows/WorkflowEditor';
import { useWorkflow } from '../hooks/useWorkflow';

/**
 * 工作流编辑页面
 */
export default function WorkflowEditorPage() {
  const { name } = useParams<{ name: string }>();
  const { workflow, saveWorkflow, runWorkflow } = useWorkflow(name);

  return (
    <div className="h-[calc(100vh-140px)] flex flex-col">
      <div className="flex items-center justify-between mb-4">
        <div className="flex items-center gap-4">
          <h1 className="text-2xl font-bold">
            {name ? `编辑: ${name}` : '创建工作流'}
          </h1>
        </div>
      </div>

      <WorkflowEditor
        workflow={workflow}
        onSave={saveWorkflow}
        onRun={runWorkflow}
      />
    </div>
  );
}
```

---

### 6. KnowledgePage - 知识库页面

**功能描述**: 管理知识库的页面。

**设计草案**:

```typescript
// KnowledgePage.tsx 设计草案

import { SearchPanel } from '../components/knowledge/SearchPanel';
import { SearchResult } from '../components/knowledge/SearchResult';
import { DocumentList } from '../components/knowledge/DocumentList';
import { CollectionList } from '../components/knowledge/CollectionList';
import { IngestDialog } from '../components/knowledge/IngestDialog';
import { useKnowledge } from '../hooks/useKnowledge';

/**
 * 知识库页面
 */
export default function KnowledgePage() {
  const {
    collections,
    documents,
    searchResults,
    search,
    ingest,
    loading,
  } = useKnowledge();

  const [ingestOpen, setIngestOpen] = useState(false);
  const [activeTab, setActiveTab] = useState<'search' | 'documents' | 'collections'>('search');

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-bold">知识库</h1>
        <Button onClick={() => setIngestOpen(true)}>
          <Upload className="h-4 w-4 mr-2" />
          摄取文档
        </Button>
      </div>

      {/* 标签切换 */}
      <Tabs value={activeTab} onValueChange={(v) => setActiveTab(v as any)}>
        <TabsList>
          <TabsTrigger value="search">搜索</TabsTrigger>
          <TabsTrigger value="documents">文档</TabsTrigger>
          <TabsTrigger value="collections">集合</TabsTrigger>
        </TabsList>

        <TabsContent value="search" className="space-y-4">
          <SearchPanel
            collections={collections}
            onSearch={search}
          />
          <SearchResult results={searchResults} />
        </TabsContent>

        <TabsContent value="documents">
          <DocumentList documents={documents} />
        </TabsContent>

        <TabsContent value="collections">
          <CollectionList collections={collections} />
        </TabsContent>
      </Tabs>

      <IngestDialog
        open={ingestOpen}
        onClose={() => setIngestOpen(false)}
        onSubmit={ingest}
        collections={collections}
      />
    </div>
  );
}
```

---

### 7. SkillsPage - 技能管理页面

**功能描述**: 管理技能的页面。

**设计草案**:

```typescript
// SkillsPage.tsx 设计草案

import { SkillList } from '../components/skills/SkillList';
import { SkillDetailModal } from '../components/skills/SkillDetailModal';
import { InstallSkillDialog } from '../components/skills/InstallSkillDialog';
import { useSkills } from '../hooks/useSkills';

/**
 * 技能管理页面
 */
export default function SkillsPage() {
  const {
    skills,
    loading,
    installSkill,
    uninstallSkill,
    configureSkill,
  } = useSkills();

  const [selectedSkill, setSelectedSkill] = useState<Skill | null>(null);
  const [installOpen, setInstallOpen] = useState(false);

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-bold">技能</h1>
        <Button onClick={() => setInstallOpen(true)}>
          <Plus className="h-4 w-4 mr-2" />
          安装技能
        </Button>
      </div>

      <SkillList
        skills={skills}
        loading={loading}
        onInstall={(skill) => installSkill(skill.id)}
        onConfigure={setSelectedSkill}
        onUninstall={(skill) => uninstallSkill(skill.id)}
      />

      <SkillDetailModal
        skill={selectedSkill}
        open={!!selectedSkill}
        onClose={() => setSelectedSkill(null)}
        onConfigure={configureSkill}
      />

      <InstallSkillDialog
        open={installOpen}
        onClose={() => setInstallOpen(false)}
        onSubmit={installSkill}
      />
    </div>
  );
}
```

---

### 8. SettingsPage - 设置页面

**功能描述**: AIZC 设置页面。

**设计草案**:

```typescript
// SettingsPage.tsx 设计草案

import { useForm } from 'react-hook-form';

/**
 * 设置页面
 */
export default function SettingsPage() {
  const { config, updateConfig } = useAizcStore();

  const form = useForm({
    defaultValues: config,
  });

  const onSubmit = (data: any) => {
    updateConfig(data);
    toast.success('设置已保存');
  };

  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-bold">设置</h1>

      <Form {...form}>
        <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-6 max-w-xl">
          {/* 默认模型 */}
          <FormField
            control={form.control}
            name="defaultModel"
            render={({ field }) => (
              <FormItem>
                <FormLabel>默认模型</FormLabel>
                <Select onValueChange={field.onChange} defaultValue={field.value}>
                  <FormControl>
                    <SelectTrigger>
                      <SelectValue />
                    </SelectTrigger>
                  </FormControl>
                  <SelectContent>
                    <SelectItem value="claude-3-opus">Claude 3 Opus</SelectItem>
                    <SelectItem value="claude-3-sonnet">Claude 3 Sonnet</SelectItem>
                    <SelectItem value="gpt-4">GPT-4</SelectItem>
                  </SelectContent>
                </Select>
              </FormItem>
            )}
          />

          {/* 默认温度 */}
          <FormField
            control={form.control}
            name="temperature"
            render={({ field }) => (
              <FormItem>
                <FormLabel>默认温度 ({field.value})</FormLabel>
                <FormControl>
                  <Slider
                    min={0}
                    max={1}
                    step={0.1}
                    value={[field.value]}
                    onValueChange={(v) => field.onChange(v[0])}
                  />
                </FormControl>
              </FormItem>
            )}
          />

          {/* 默认选项 */}
          <div className="space-y-4">
            <FormField
              control={form.control}
              name="enableRag"
              render={({ field }) => (
                <FormItem className="flex items-center gap-2">
                  <FormControl>
                    <Switch checked={field.value} onCheckedChange={field.onChange} />
                  </FormControl>
                  <FormLabel>默认启用 RAG</FormLabel>
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="enableAutoTools"
              render={({ field }) => (
                <FormItem className="flex items-center gap-2">
                  <FormControl>
                    <Switch checked={field.value} onCheckedChange={field.onChange} />
                  </FormControl>
                  <FormLabel>默认自动调用工具</FormLabel>
                </FormItem>
              )}
            />
          </div>

          <Button type="submit">保存设置</Button>
        </form>
      </Form>
    </div>
  );
}
```

---

## 统一导出 (index.ts)

```typescript
// index.ts 设计草案

export { default as OverviewPage } from './OverviewPage';
export { default as ChatPage } from './ChatPage';
export { default as AgentsPage } from './AgentsPage';
export { default as WorkflowsPage } from './WorkflowsPage';
export { default as WorkflowEditorPage } from './WorkflowEditorPage';
export { default as KnowledgePage } from './KnowledgePage';
export { default as SkillsPage } from './SkillsPage';
export { default as SettingsPage } from './SettingsPage';
```

---

## 路由配置

```typescript
// 在 App.tsx 或路由配置文件中

import {
  OverviewPage,
  ChatPage,
  AgentsPage,
  WorkflowsPage,
  WorkflowEditorPage,
  KnowledgePage,
  SkillsPage,
  SettingsPage,
} from '@/features/aizc/pages';

<Route path="/aizc" element={<AizcLayout />}>
  <Route index element={<OverviewPage />} />
  <Route path="chat" element={<ChatPage />} />
  <Route path="agents" element={<AgentsPage />} />
  <Route path="workflows" element={<WorkflowsPage />} />
  <Route path="workflows/new" element={<WorkflowEditorPage />} />
  <Route path="workflows/:name" element={<WorkflowEditorPage />} />
  <Route path="knowledge" element={<KnowledgePage />} />
  <Route path="skills" element={<SkillsPage />} />
  <Route path="settings" element={<SettingsPage />} />
</Route>
```

---

**维护者**: GAAS Platform Team
**最后更新**: 2026-03-20
