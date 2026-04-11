/**
 * Agent 工作数据板组件
 * 右侧边栏显示 Agent 任务状态、执行日志、任务看板
 */

import { useState } from 'react';
import { motion, AnimatePresence } from 'framer-motion';
import {
  Bot,
  Terminal,
  Layout,
  FolderOpen,
  Play,
  Pause,
  RotateCcw,
  CheckCircle2,
  AlertCircle,
  Clock,
  ChevronDown,
  ChevronRight,
  MoreHorizontal,
  Filter,
  Search,
  FileText,
  Image,
  Download,
  Eye,
} from 'lucide-react';
import { useLanguage } from '@/context/LanguageContext';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { ScrollArea } from '@/components/ui/scroll-area';
import { Badge } from '@/components/ui/badge';
import { Progress } from '@/components/ui/progress';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from '@/components/ui/tooltip';
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from '@/components/ui/collapsible';
import type {
  Agent,
  AgentTask,
  TaskLog,
  TaskBoard,
  SharedFile,
} from '../types';
import { useCollaborationStore } from '../store/collaborationStore';

// 日志级别颜色
const logLevelColors = {
  info: 'text-blue-400',
  warning: 'text-amber-400',
  error: 'text-red-400',
  success: 'text-emerald-400',
};

const logLevelBgColors = {
  info: 'bg-blue-500/20',
  warning: 'bg-amber-500/20',
  error: 'bg-red-500/20',
  success: 'bg-emerald-500/20',
};

// 任务状态配置
const taskStatusConfig = {
  pending: { label: '待执行', color: 'text-gray-400', bg: 'bg-gray-500/20', icon: Clock },
  running: { label: '进行中', color: 'text-blue-400', bg: 'bg-blue-500/20', icon: Play },
  completed: { label: '已完成', color: 'text-emerald-400', bg: 'bg-emerald-500/20', icon: CheckCircle2 },
  failed: { label: '失败', color: 'text-red-400', bg: 'bg-red-500/20', icon: AlertCircle },
};

const priorityColors = {
  low: 'bg-gray-500/20 text-gray-400',
  medium: 'bg-blue-500/20 text-blue-400',
  high: 'bg-amber-500/20 text-amber-400',
  urgent: 'bg-red-500/20 text-red-400',
};

// Agent 任务卡片
function AgentTaskCard({ task }: { task: AgentTask }) {
  const [isExpanded, setIsExpanded] = useState(task.status === 'running');
  const config = taskStatusConfig[task.status];
  const StatusIcon = config.icon;

  return (
    <Collapsible open={isExpanded} onOpenChange={setIsExpanded}>
      <div className="rounded-xl border border-white/10 bg-slate-800/30 overflow-hidden">
        {/* 任务头部 */}
        <CollapsibleTrigger asChild>
          <div className="flex items-center gap-3 p-3 cursor-pointer hover:bg-white/5 transition-colors">
            <div className={`w-8 h-8 rounded-lg ${config.bg} flex items-center justify-center`}>
              <StatusIcon className={`w-4 h-4 ${config.color}`} />
            </div>
            <div className="flex-1 min-w-0">
              <p className="text-sm font-medium text-gray-200 truncate">{task.name}</p>
              <p className="text-xs text-gray-500 truncate">{task.description}</p>
            </div>
            <div className="flex items-center gap-2">
              <Badge variant="secondary" className={`${priorityColors[task.priority]} text-xs`}>
                {task.priority}
              </Badge>
              {task.status === 'running' && (
                <span className="text-xs text-blue-400">{task.progress}%</span>
              )}
              {isExpanded ? (
                <ChevronDown className="w-4 h-4 text-gray-500" />
              ) : (
                <ChevronRight className="w-4 h-4 text-gray-500" />
              )}
            </div>
          </div>
        </CollapsibleTrigger>

        {/* 进度条 */}
        {task.status === 'running' && (
          <div className="px-3 pb-3">
            <Progress value={task.progress} className="h-1 bg-slate-700" />
          </div>
        )}

        {/* 展开的日志内容 */}
        <CollapsibleContent>
          <div className="border-t border-white/10">
            {/* 时间信息 */}
            <div className="px-3 py-2 flex items-center gap-4 text-xs text-gray-500">
              <span>创建于 {new Date(task.createdAt).toLocaleString()}</span>
              {task.startedAt && (
                <span>开始于 {new Date(task.startedAt).toLocaleString()}</span>
              )}
            </div>

            {/* 日志列表 */}
            <ScrollArea className="max-h-48">
              <div className="px-3 pb-3 space-y-1">
                {task.logs.length === 0 ? (
                  <p className="text-xs text-gray-500 text-center py-4">暂无日志</p>
                ) : (
                  task.logs.map((log) => (
                    <div
                      key={log.id}
                      className="flex items-start gap-2 text-xs py-1"
                    >
                      <span className="text-gray-500 whitespace-nowrap">
                        {new Date(log.timestamp).toLocaleTimeString()}
                      </span>
                      <Badge
                        variant="secondary"
                        className={`${logLevelBgColors[log.level]} ${logLevelColors[log.level]} text-[10px] px-1 py-0 h-4 min-w-[50px] text-center`}
                      >
                        {log.level}
                      </Badge>
                      <span className="text-gray-300 flex-1">{log.message}</span>
                    </div>
                  ))
                )}
              </div>
            </ScrollArea>

            {/* 操作按钮 */}
            <div className="flex items-center gap-2 px-3 py-2 border-t border-white/10">
              {task.status === 'pending' && (
                <Button size="sm" className="bg-blue-500 hover:bg-blue-600 text-white">
                  <Play className="w-3 h-3 mr-1" />
                  开始
                </Button>
              )}
              {task.status === 'running' && (
                <Button size="sm" variant="outline" className="border-amber-500/50 text-amber-400">
                  <Pause className="w-3 h-3 mr-1" />
                  暂停
                </Button>
              )}
              {(task.status === 'completed' || task.status === 'failed') && (
                <Button size="sm" variant="outline">
                  <RotateCcw className="w-3 h-3 mr-1" />
                  重试
                </Button>
              )}
              <Button size="sm" variant="ghost" className="text-gray-400">
                <Terminal className="w-3 h-3 mr-1" />
                查看详情
              </Button>
            </div>
          </div>
        </CollapsibleContent>
      </div>
    </Collapsible>
  );
}

// Agent 卡片
function AgentCard({ agent }: { agent: Agent }) {
  return (
    <TooltipProvider delayDuration={300}>
      <Tooltip>
        <TooltipTrigger asChild>
          <div className="flex items-center gap-2 p-2 rounded-xl hover:bg-white/5 cursor-pointer transition-colors group">
            <div className="relative">
              {agent.avatar ? (
                <img
                  src={agent.avatar}
                  alt={agent.displayName}
                  className="w-8 h-8 rounded-full bg-slate-700"
                />
              ) : (
                <div className="w-8 h-8 rounded-full bg-gradient-to-br from-purple-500 to-blue-500 flex items-center justify-center">
                  <Bot className="w-4 h-4 text-white" />
                </div>
              )}
              <span
                className={`absolute -bottom-0.5 -right-0.5 w-2.5 h-2.5 rounded-full border-2 border-slate-900 ${
                  agent.status === 'online'
                    ? 'bg-emerald-500'
                    : agent.status === 'busy'
                    ? 'bg-red-500'
                    : 'bg-gray-500'
                }`}
              />
            </div>
            <div className="flex-1 min-w-0">
              <p className="text-sm font-medium text-gray-200 truncate">{agent.displayName}</p>
              <p className="text-xs text-gray-500 truncate">
                {agent.currentTask ? agent.currentTask.name : '空闲'}
              </p>
            </div>
            {agent.currentTask && (
              <Badge
                variant="secondary"
                className={`${taskStatusConfig[agent.currentTask.status].bg} ${
                  taskStatusConfig[agent.currentTask.status].color
                } text-xs`}
              >
                {agent.currentTask.progress}%
              </Badge>
            )}
          </div>
        </TooltipTrigger>
        <TooltipContent side="left" className="bg-slate-800 border-white/10 max-w-xs">
          <div className="space-y-2">
            <div className="flex items-center gap-2">
              <span className="font-medium text-white">{agent.displayName}</span>
              <Badge variant="secondary" className="bg-purple-500/20 text-purple-300 text-xs">
                {agent.role}
              </Badge>
            </div>
            <p className="text-xs text-gray-400">{agent.description}</p>
            <div className="flex flex-wrap gap-1">
              {agent.capabilities.map((cap) => (
                <Badge
                  key={cap}
                  variant="secondary"
                  className="bg-gray-700/50 text-gray-300 text-xs"
                >
                  {cap}
                </Badge>
              ))}
            </div>
            {agent.currentTask && (
              <div className="pt-2 border-t border-white/10">
                <p className="text-xs text-gray-400">当前任务:</p>
                <p className="text-sm text-gray-200">{agent.currentTask.name}</p>
                <Progress value={agent.currentTask.progress} className="h-1 mt-1" />
              </div>
            )}
          </div>
        </TooltipContent>
      </Tooltip>
    </TooltipProvider>
  );
}

// 任务看板列
function TaskBoardColumn({ column }: { column: any }) {
  const [isExpanded, setIsExpanded] = useState(true);

  return (
    <div className="rounded-xl border border-white/10 bg-slate-800/30 overflow-hidden">
      <button
        onClick={() => setIsExpanded(!isExpanded)}
        className="w-full flex items-center gap-2 px-3 py-2 hover:bg-white/5 transition-colors"
      >
        <div
          className="w-3 h-3 rounded-full"
          style={{ backgroundColor: column.color }}
        />
        <span className="text-sm font-medium text-gray-200 flex-1 text-left">
          {column.name}
        </span>
        <Badge variant="secondary" className="bg-gray-700/50 text-gray-400 text-xs">
          {column.tasks.length}/{column.wipLimit}
        </Badge>
        {isExpanded ? (
          <ChevronDown className="w-4 h-4 text-gray-500" />
        ) : (
          <ChevronRight className="w-4 h-4 text-gray-500" />
        )}
      </button>

      <AnimatePresence>
        {isExpanded && (
          <motion.div
            initial={{ height: 0 }}
            animate={{ height: 'auto' }}
            exit={{ height: 0 }}
            className="overflow-hidden"
          >
            <div className="p-2 space-y-2">
              {column.tasks.map((task: any) => (
                <div
                  key={task.id}
                  className="p-2 rounded-lg bg-slate-700/30 border border-white/5 hover:border-white/10 transition-colors cursor-pointer"
                >
                  <p className="text-sm text-gray-200 line-clamp-2">{task.title}</p>
                  {task.assignee && (
                    <div className="flex items-center gap-1 mt-1">
                      <img
                        src={task.assignee.avatar}
                        alt={task.assignee.displayName}
                        className="w-5 h-5 rounded-full"
                      />
                      <span className="text-xs text-gray-500">
                        {task.assignee.displayName}
                      </span>
                    </div>
                  )}
                  <div className="flex flex-wrap gap-1 mt-2">
                    {task.labels.map((label: string) => (
                      <Badge
                        key={label}
                        variant="secondary"
                        className="bg-gray-700/50 text-gray-400 text-[10px] px-1"
                      >
                        {label}
                      </Badge>
                    ))}
                  </div>
                </div>
              ))}
            </div>
          </motion.div>
        )}
      </AnimatePresence>
    </div>
  );
}

// 文件项组件
function FileItem({ file }: { file: SharedFile }) {
  const getIcon = () => {
    if (file.mimeType.startsWith('image/')) return <Image className="w-5 h-5 text-blue-400" />;
    if (file.mimeType === 'text/markdown') return <FileText className="w-5 h-5 text-purple-400" />;
    return <FileText className="w-5 h-5 text-gray-400" />;
  };

  return (
    <div className="flex items-center gap-2 p-2 rounded-xl hover:bg-white/5 cursor-pointer group transition-colors">
      {getIcon()}
      <div className="flex-1 min-w-0">
        <p className="text-sm text-gray-200 truncate">{file.name}</p>
        <p className="text-xs text-gray-500">
          {(file.size / 1024).toFixed(1)} KB · v{file.version}
        </p>
      </div>
      <div className="flex items-center gap-1 opacity-0 group-hover:opacity-100 transition-opacity">
        <Button variant="ghost" size="icon" className="h-7 w-7">
          <Eye className="w-4 h-4" />
        </Button>
        <Button variant="ghost" size="icon" className="h-7 w-7">
          <Download className="w-4 h-4" />
        </Button>
      </div>
    </div>
  );
}

// 主组件
export function AgentDashboard() {
  const { isZh } = useLanguage();
  const [searchQuery, setSearchQuery] = useState('');
  const agentPanelExpanded = useCollaborationStore(
    (state) => state.agentPanelExpanded
  );
  const toggleAgentPanel = useCollaborationStore(
    (state) => state.toggleAgentPanel
  );

  const agents = useCollaborationStore((state) =>
    state.members.filter((m) => m.type === 'agent') as Agent[]
  );
  const agentTasks = useCollaborationStore((state) => state.agentTasks);
  const taskBoard = useCollaborationStore((state) => state.taskBoard);
  const sharedFiles = useCollaborationStore((state) => state.sharedFiles);

  if (!agentPanelExpanded) {
    return (
      <div className="w-12 h-full flex flex-col items-center py-4 border-l border-white/5 bg-slate-900/30">
        <TooltipProvider>
          <Tooltip>
            <TooltipTrigger asChild>
              <Button
                variant="ghost"
                size="icon"
                onClick={toggleAgentPanel}
                className="text-gray-400 hover:text-white"
              >
                <ChevronLeft className="w-5 h-5" />
              </Button>
            </TooltipTrigger>
            <TooltipContent side="left">{isZh ? '展开面板' : 'Expand Panel'}</TooltipContent>
          </Tooltip>
        </TooltipProvider>
      </div>
    );
  }

  return (
    <div className="w-80 h-full flex flex-col border-l border-white/5 bg-slate-900/30">
      {/* 头部 */}
      <div className="flex items-center justify-between px-4 py-3 border-b border-white/5">
        <div className="flex items-center gap-2">
          <div className="w-8 h-8 rounded-lg bg-gradient-to-br from-purple-500/20 to-blue-500/20 border border-purple-500/20 flex items-center justify-center">
            <Bot className="w-4 h-4 text-purple-400" />
          </div>
          <h3 className="text-sm font-semibold text-gray-200">
            {isZh ? 'Agent 工作区' : 'Agent Workspace'}
          </h3>
        </div>
        <Button
          variant="ghost"
          size="icon"
          onClick={toggleAgentPanel}
          className="h-7 w-7 text-gray-500 hover:text-gray-300"
        >
          <ChevronRight className="w-4 h-4" />
        </Button>
      </div>

      {/* 标签页 */}
      <Tabs defaultValue="tasks" className="flex-1">
        <TabsList className="w-full grid grid-cols-4 bg-slate-800/50 p-1 m-0 rounded-none border-b border-white/5">
          <TabsTrigger
            value="tasks"
            className="data-[state=active]:bg-slate-700 text-xs"
          >
            <Terminal className="w-3 h-3 mr-1" />
            {isZh ? '任务' : 'Tasks'}
          </TabsTrigger>
          <TabsTrigger
            value="agents"
            className="data-[state=active]:bg-slate-700 text-xs"
          >
            <Bot className="w-3 h-3 mr-1" />
            {isZh ? 'Agents' : 'Agents'}
          </TabsTrigger>
          <TabsTrigger
            value="board"
            className="data-[state=active]:bg-slate-700 text-xs"
          >
            <Layout className="w-3 h-3 mr-1" />
            {isZh ? '看板' : 'Board'}
          </TabsTrigger>
          <TabsTrigger
            value="files"
            className="data-[state=active]:bg-slate-700 text-xs"
          >
            <FolderOpen className="w-3 h-3 mr-1" />
            {isZh ? '文件' : 'Files'}
          </TabsTrigger>
        </TabsList>

        {/* 任务标签 */}
        <TabsContent value="tasks" className="flex-1 h-[calc(100%-40px)]">
          <ScrollArea className="h-full px-3 py-2">
            <div className="space-y-2">
              {/* 进行中任务 */}
              <div>
                <h4 className="text-xs font-semibold text-gray-500 uppercase tracking-wider mb-2">
                  {isZh ? '进行中' : 'Running'}
                </h4>
                {agentTasks
                  .filter((t) => t.status === 'running')
                  .map((task) => (
                    <AgentTaskCard key={task.id} task={task} />
                  ))}
              </div>

              {/* 待执行任务 */}
              <div>
                <h4 className="text-xs font-semibold text-gray-500 uppercase tracking-wider mb-2">
                  {isZh ? '待执行' : 'Pending'}
                </h4>
                {agentTasks
                  .filter((t) => t.status === 'pending')
                  .map((task) => (
                    <AgentTaskCard key={task.id} task={task} />
                  ))}
              </div>

              {/* 已完成任务 */}
              <div>
                <h4 className="text-xs font-semibold text-gray-500 uppercase tracking-wider mb-2">
                  {isZh ? '已完成' : 'Completed'}
                </h4>
                {agentTasks
                  .filter((t) => t.status === 'completed' || t.status === 'failed')
                  .slice(0, 3)
                  .map((task) => (
                    <AgentTaskCard key={task.id} task={task} />
                  ))}
              </div>
            </div>
          </ScrollArea>
        </TabsContent>

        {/* Agents 标签 */}
        <TabsContent value="agents" className="flex-1 h-[calc(100%-40px)]">
          <ScrollArea className="h-full px-3 py-2">
            <div className="space-y-1">
              {agents.map((agent) => (
                <AgentCard key={agent.id} agent={agent} />
              ))}
            </div>
          </ScrollArea>
        </TabsContent>

        {/* 看板标签 */}
        <TabsContent value="board" className="flex-1 h-[calc(100%-40px)]">
          <ScrollArea className="h-full px-3 py-2">
            {taskBoard ? (
              <div className="space-y-2">
                {taskBoard.columns.map((column) => (
                  <TaskBoardColumn key={column.id} column={column} />
                ))}
              </div>
            ) : (
              <div className="flex flex-col items-center justify-center h-full text-gray-500">
                <Layout className="w-12 h-12 mb-2" />
                <p className="text-sm">{isZh ? '暂无看板' : 'No board'}</p>
              </div>
            )}
          </ScrollArea>
        </TabsContent>

        {/* 文件标签 */}
        <TabsContent value="files" className="flex-1 h-[calc(100%-40px)]">
          <ScrollArea className="h-full px-3 py-2">
            <div className="space-y-1">
              {sharedFiles.map((file) => (
                <FileItem key={file.id} file={file} />
              ))}
            </div>
          </ScrollArea>
        </TabsContent>
      </Tabs>
    </div>
  );
}

// ChevronLeft icon component for toggle
function ChevronLeft({ className }: { className?: string }) {
  return (
    <svg
      xmlns="http://www.w3.org/2000/svg"
      width="24"
      height="24"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      className={className}
    >
      <path d="m15 18-6-6 6-6" />
    </svg>
  );
}
