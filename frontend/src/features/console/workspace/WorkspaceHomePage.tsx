/**
 * Workspace 开发工作台
 * 完全参考金融工作台的设计，集成 AIZC CLI 参数控制
 */

import { useQuery } from '@tanstack/react-query';
import { apiClient } from '@/services/api';
import { useToast } from '@/components/ui/use-toast';
import { Skeleton } from "@/components/ui/skeleton";
import { useEffect, useState, useRef } from 'react';
import { useNavigationAdapter } from '@/packages/core/platform';
import {
  Code,
  Globe,
  Settings,
  Play,
  ChevronDown,
  Zap,
  Brain,
  Database,
  GitBranch,
  FolderOpen,
  Terminal,
  Send,
  Paperclip,
  Server,
  Plus,
  Edit,
  Minus,
  Trash2,
  X,
  Loader2,
  FileText,
  Image,
  Mic,
  Check,
  Search,
  ChevronLeft,
} from 'lucide-react';
import { Button } from '../../../components/ui/button';
import { useLanguage } from '../../../context/LanguageContext';
import { listProjects, type Project as WorkspaceProject } from '../../../services/workspace';
import { startAizcWorkspace, getAizcWorkspace, type AizcWorkspace } from '../../../services/aizcWorkspace';
import { createRuntimeSession, listRuntimeSessions, getVSCodeToken } from '../../../services/runtime-sessions';
import { getAizcConfig, saveAizcConfig, restartAizcWorkspace } from '../../../services/unified-market';
import BrowserViewport from './components/BrowserViewport';
import { AgentDialog } from './components/AgentDialog';

interface Project {
  id: string;
  name: string;
  description?: string;
  status?: string;
  updated_at?: string;
  created_at?: string;
  openhands_runtime_url?: string;
  previewUrl?: string;
}

type SidebarMode = 'agents' | 'workflows' | 'knowledge';
type WorkspaceMode = 'chat' | 'coder' | 'browser' | 'settings';
type DeviceType = 'desktop' | 'tablet' | 'mobile';

// AIZC 配置类型
interface AizcConfig {
  models: {
    interactive_dev: string;
    code_analysis: string;
    reasoning_tasks: string;
    function_calling: string;
    long_context: string;
    documentation: string;
    vision: string;
    simple_chat: string;
    knowledge_search: string;
    web_tools: string;
    code_generation: string;
  };
  routing: {
    instant: { models: string[]; max_latency: number };
    medium: { models: string[]; max_latency: number };
    high: { models: string[]; max_latency: number };
  };
  defaults: {
    llm: {
      temperature: number;
      max_tokens: number;
      stream: boolean;
      model: string;
      quality_model: string;
    };
    rag: {
      search_limit: number;
      use_hybrid_search: boolean;
      hybrid_weight: number;
    };
    workflow: {
      poll_interval: number;
      max_wait: number;
      default_priority: number;
    };
  };
  services: {
    litellm: {
      base_url: string;
      api_key: string;
    };
    r2r: {
      base_url: string;
      username: string;
      password: string;
    };
    hatchet: {
      api_url: string;
      tenant_id: string;
    };
  };
}

// AI Agent 类型
interface Agent {
  id: string;
  name: string;
  description: string;
  status: 'online' | 'offline' | 'busy';
  type: 'chat' | 'code' | 'analysis' | 'automation';
  model?: string;
  config?: any;
  avatar?: string;
  color?: string;
  capabilities: string[];
}

// 工作流类型
interface Workflow {
  id: string;
  name: string;
  status: 'running' | 'completed' | 'failed' | 'paused';
  executions: number;
  lastRun: string;
  description?: string;
}

// 知识库文件类型
interface KnowledgeFile {
  id: string;
  name: string;
  size: string;
  uploadTime: string;
  type: string;
  status: 'processed' | 'processing' | 'error';
}

// 聊天消息类型
interface ChatMessage {
  id: string;
  role: 'user' | 'assistant';
  content: string;
  timestamp: Date;
  attachments?: { name: string; type: string; size: string }[];
}

export default function WorkspaceHomePage() {
  const { data, isLoading, error, refetch } = useQuery({
    queryKey: ['workspacehomes'],
    queryFn: async () => {
      const response = await apiClient.get('/v2/workspacehomes');
      return response.data;
    }
  });

  const { isZh } = useLanguage();
  const navigation = useNavigationAdapter();

  const [currentProject, setCurrentProject] = useState<Project | null>(null);
  const [projects, setProjects] = useState<Project[]>([]);
  const [aizcWorkspace, setAizcWorkspace] = useState<AizcWorkspace | null>(null);
  const [aizcLoading, setAizcLoading] = useState(false);
  const [aizcError, setAizcError] = useState<string | null>(null);
  const [coderUrl, setCoderUrl] = useState<string | null>(null);
  const [runtimeLoading, setRuntimeLoading] = useState(false);

  const [agentDialogOpen, setAgentDialogOpen] = useState(false);
  const [editingAgent, setEditingAgent] = useState<Agent | null>(null);

  // 状态
  const [sidebarMode, setSidebarMode] = useState<SidebarMode>('agents');
  const [workspaceMode, setWorkspaceMode] = useState<WorkspaceMode>('chat');
  const [currentDevice, setCurrentDevice] = useState<DeviceType>('desktop');

  // WebSocket 连接状态
  const [wsConnected, setWsConnected] = useState(false);
  const [wsError, setWsError] = useState<string | null>(null);

  // 项目选择器状态
  const [projectSelectorOpen, setProjectSelectorOpen] = useState(false);
  const [projectSearch, setProjectSearch] = useState('');

  // AI Agents 状态
  const [agents, setAgents] = useState<Agent[]>([
    { id: '1', name: 'Code Review Assistant', description: 'AI代码审查助手', status: 'online', type: 'code', model: 'deepseek-v3', color: 'from-blue-500 to-cyan-500', capabilities: [] },
    { id: '2', name: 'Documentation Writer', description: '文档生成助手', status: 'online', type: 'automation', model: 'claude-sonnet', color: 'from-purple-500 to-pink-500', capabilities: [] },
    { id: '3', name: 'Bug Finder', description: 'Bug检测助手', status: 'offline', type: 'analysis', model: 'gpt-4', color: 'from-orange-500 to-red-500', capabilities: [] },
  ]);

  // 工作流状态
  const [workflows, setWorkflows] = useState<Workflow[]>([
    { id: '1', name: 'AIZC 自动化部署', status: 'running', executions: 12, lastRun: '5分钟前', description: '自动部署 AIZC 工作空间' },
    { id: '2', name: '代码质量检查', status: 'completed', executions: 8, lastRun: '1小时前', description: '运行 ESLint 和单元测试' },
    { id: '3', name: '文档自动生成', status: 'failed', executions: 3, lastRun: '2小时前', description: '从代码注释生成文档' },
  ]);

  // 知识库文件状态
  const [knowledgeFiles, setKnowledgeFiles] = useState<KnowledgeFile[]>([
    { id: '1', name: 'AIZC 技术文档.pdf', size: '2.3MB', uploadTime: '1天前', type: 'pdf', status: 'processed' },
    { id: '2', name: 'API参考手册.docx', size: '1.8MB', uploadTime: '2天前', type: 'docx', status: 'processed' },
    { id: '3', name: '最佳实践.txt', size: '456KB', uploadTime: '3天前', type: 'txt', status: 'processed' },
  ]);

  // 聊天状态
  const [chatInput, setChatInput] = useState('');
  const [chatMessages, setChatMessages] = useState<ChatMessage[]>([
    { id: '1', role: 'assistant', content: isZh ? '你好！我是你的 AI 开发助手。我可以帮助你编写代码、调试问题、审查代码等。请描述你的需求。' : 'Hello! I am your AI development assistant. I can help you write code, debug issues, review code, and more. Please describe your needs.', timestamp: new Date() },
  ]);
  const [isSending, setIsSending] = useState(false);
  const [attachments, setAttachments] = useState<{ name: string; type: string; size: string }[]>([]);
  const fileInputRef = useRef<HTMLInputElement>(null);

  // AIZC 配置状态
  const [aizcConfig, setAizcConfig] = useState<AizcConfig>({
    models: {
      interactive_dev: 'glm-4.5',
      code_analysis: 'deepseek-v3.2',
      reasoning_tasks: 'deepseek-r1',
      function_calling: 'glm-4.5',
      long_context: 'doubao-1.5-pro-256k',
      documentation: 'deepseek-v3.2',
      vision: 'glm-4.5v',
      simple_chat: 'glm-4.5',
      knowledge_search: 'glm-4.5',
      web_tools: 'doubao-seed-1-6-flash-250828',
      code_generation: 'doubao-seed-code-preview-251028',
    },
    routing: {
      instant: { models: ['glm-4.5', 'glm-4.6', 'doubao-seed-1-6-flash-250828'], max_latency: 1000 },
      medium: { models: ['glm-4.7', 'deepseek-v3', 'kimi-k2'], max_latency: 3000 },
      high: { models: ['deepseek-v3.2', 'deepseek-r1', 'claude-sonnet'], max_latency: 10000 },
    },
    defaults: {
      llm: {
        model: 'gemini-2.5-flash',
        quality_model: 'gemini-2.5-pro',
        temperature: 0.7,
        max_tokens: 2048,
        stream: true,
      },
      rag: {
        search_limit: 10,
        use_hybrid_search: true,
        hybrid_weight: 0.7,
      },
      workflow: {
        poll_interval: 2,
        max_wait: 300,
        default_priority: 1,
      },
    },
    services: {
      litellm: {
        base_url: 'http://10.54.1.24:4000/v1',
        api_key: 'sk-1234',
      },
      r2r: {
        base_url: 'http://10.54.1.43:7272',
        username: 'admin@example.com',
        password: 'change_me_immediately',
      },
      hatchet: {
        api_url: 'http://10.54.1.21:8080/api/v1/stable',
        tenant_id: 'bb214807-246e-43a5-a25d-41761d1cff9e',
      },
    },
  });

  // 加载项目列表
  useEffect(() => {
    (async () => {
      try {
        const resp = await listProjects(1, 50);
        const list: Project[] = (resp.items || []).map((p: WorkspaceProject) => ({
          id: p.id,
          name: p.name,
          description: p.description,
          status: p.status,
          updated_at: p.updated_at,
          created_at: p.created_at,
          openhands_runtime_url: (p as any).openhands_runtime_url,
          previewUrl: (p as any).preview_url,
        }));
        setProjects(list);
        setCurrentProject(list[0] || null);
      } catch (e) {
        console.error('Failed to load projects:', e);
      }
    })();
  }, []);

  // 根据当前项目加载 AIZC 工作区
  useEffect(() => {
    if (!currentProject?.id) {
      setAizcWorkspace(null);
      return;
    }
    (async () => {
      try {
        setAizcLoading(true);
        setAizcError(null);
        const ws = await getAizcWorkspace(currentProject.id);
        setAizcWorkspace(ws);
      } catch (e: any) {
        setAizcError(e?.message || (isZh ? '无法获取 AIZC 工作区状态' : 'Failed to load AIZC workspace'));
      } finally {
        setAizcLoading(false);
      }
    })();
  }, [currentProject?.id, isZh]);

  // 加载AIZC配置
  useEffect(() => {
    if (!currentProject?.id) return;
    (async () => {
      try {
        const config = await getAizcConfig(currentProject.id);
        setAizcConfig(config);
      } catch (e) {
        console.warn('Failed to load AIZC config, using defaults:', e);
      }
    })();
  }, [currentProject?.id]);

  // WebSocket 实时状态同步
  useEffect(() => {
    if (!currentProject?.id) {
      setWsConnected(false);
      setWsError(null);
      return;
    }

    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    const host = window.location.hostname;
    const port = import.meta.env.VITE_GATEWAY_PORT || '8051';
    const wsUrl = `${protocol}//${host}:${port}/api/v2/projects/${currentProject.id}/aizc/status`;

    const ws = new WebSocket(wsUrl);

    ws.onopen = () => {
      setWsConnected(true);
      setWsError(null);
    };

    ws.onmessage = (event) => {
      try {
        const message = JSON.parse(event.data);
        switch (message.type) {
          case 'status':
            if (message.data?.pod) {
              setAizcWorkspace((prev) => ({
                ...prev,
                ...message.data.pod,
              }));
            }
            break;
          case 'pod_event':
            if (message.data) {
              const { phase, ready, url } = message.data;
              setAizcWorkspace((prev) => ({
                ...prev,
                status: phase || prev?.status,
                url: url || prev?.url,
                ready: ready !== undefined ? ready : prev?.ready,
              }));
            }
            break;
          case 'config_updated':
            if (message.data?.config) {
              setAizcConfig(message.data.config);
            }
            break;
        }
      } catch (e) {
        console.error('[WebSocket] Failed to parse message:', e);
      }
    };

    ws.onerror = () => {
      setWsError(isZh ? 'WebSocket 连接错误' : 'WebSocket connection error');
      setWsConnected(false);
    };

    ws.onclose = () => {
      setWsConnected(false);
    };

    return () => {
      if (ws.readyState === WebSocket.OPEN || ws.readyState === WebSocket.CONNECTING) {
        ws.close();
      }
    };
  }, [currentProject?.id, isZh]);

  const handleStartAizcWorkspace = async () => {
    if (!currentProject?.id) {
      navigation.push('/console/projects?from=workspace');
      return;
    }
    try {
      setAizcLoading(true);
      setAizcError(null);
      const ws = await startAizcWorkspace(currentProject.id);
      setAizcWorkspace(ws);
    } catch (e: any) {
      setAizcError(e?.response?.data?.detail || e?.message || (isZh ? '启动 AIZC 工作区失败' : 'Failed to start AIZC workspace'));
    } finally {
      setAizcLoading(false);
    }
  };

  const handleOpenCoder = async () => {
    if (!currentProject?.id) return;
    try {
      setRuntimeLoading(true);
      if (!aizcWorkspace?.url) {
        try {
          const ws = await startAizcWorkspace(currentProject.id);
          setAizcWorkspace(ws);
        } catch (e) {
          console.warn('AIZC workspace not ready, proceeding with runtime session:', e);
        }
      }
      const sessions = await listRuntimeSessions(currentProject.id);
      const running = sessions.find((s) => s.status === 'running');
      const target = running || (await createRuntimeSession({
        project_id: currentProject.id,
        template: { working_dir: '/workspace', environment: { AIZC_PROJECT_ID: currentProject.id } },
        ttl_minutes: 120,
      }));
      const tokenInfo = await getVSCodeToken(target.id);
      setCoderUrl(tokenInfo.url);
      setWorkspaceMode('coder');
    } catch (e: any) {
      setAizcError(e?.message || (isZh ? '启动 CODER 失败' : 'Failed to start CODER'));
    } finally {
      setRuntimeLoading(false);
    }
  };

  const handleSaveConfig = async () => {
    if (!currentProject?.id) return;
    try {
      await saveAizcConfig(currentProject.id, aizcConfig);
      await restartAizcWorkspace(currentProject.id);
      if (typeof window !== 'undefined' && (window as any).toast) {
        (window as any).toast.success(isZh ? '配置已保存并重启AIZC' : 'Config saved and AIZC restarted');
      }
    } catch (e: any) {
      setAizcError(e?.message || (isZh ? '保存配置失败' : 'Failed to save configuration'));
    }
  };

  // ===== AI Agent 功能 =====
  const handleCreateAgent = () => {
    setEditingAgent(null);
    setAgentDialogOpen(true);
  };

  const handleEditAgent = (agent: Agent) => {
    setEditingAgent(agent);
    setAgentDialogOpen(true);
  };

  const handleDeleteAgent = (agentId: string) => {
    if (confirm(isZh ? '确定要删除此 AI 代理吗？' : 'Are you sure you want to delete this AI agent?')) {
      setAgents(agents.filter(a => a.id !== agentId));
    }
  };

  const handleAgentSuccess = (agentData?: Agent) => {
    if (editingAgent && agentData) {
      setAgents(agents.map(a => a.id === editingAgent.id ? { ...agentData, id: editingAgent.id } : a));
    } else if (agentData) {
      setAgents([...agents, { ...agentData, id: Date.now().toString() }]);
    }
    setEditingAgent(null);
  };

  // ===== 工作流功能 =====
  const handleCreateWorkflow = () => {
    navigation.push('/console/workflows');
  };

  const handleEditWorkflow = (workflowId: string) => {
    navigation.push(`/console/workflows?id=${workflowId}`);
  };

  const handleDeleteWorkflow = (workflowId: string) => {
    if (confirm(isZh ? '确定要删除此工作流吗？' : 'Are you sure you want to delete this workflow?')) {
      setWorkflows(workflows.filter(w => w.id !== workflowId));
    }
  };

  const handleToggleWorkflow = (workflowId: string) => {
    setWorkflows(workflows.map(w => {
      if (w.id === workflowId) {
        return { ...w, status: w.status === 'running' ? 'paused' : 'running' };
      }
      return w;
    }));
  };

  // ===== 知识库功能 =====
  const handleFileUpload = () => {
    fileInputRef.current?.click();
  };

  const handleFileSelect = (e: React.ChangeEvent<HTMLInputElement>) => {
    const files = e.target.files;
    if (files) {
      Array.from(files).forEach(file => {
        const newFile: KnowledgeFile = {
          id: Date.now().toString() + Math.random().toString(36).substr(2, 9),
          name: file.name,
          size: `${(file.size / 1024 / 1024).toFixed(2)}MB`,
          uploadTime: isZh ? '刚刚' : 'Just now',
          type: file.name.split('.').pop() || 'unknown',
          status: 'processing',
        };
        setKnowledgeFiles(prev => [newFile, ...prev]);
        setTimeout(() => {
          setKnowledgeFiles(prev => prev.map(f => f.id === newFile.id ? { ...f, status: 'processed' } : f));
        }, 2000);
      });
    }
    if (fileInputRef.current) {
      fileInputRef.current.value = '';
    }
  };

  const handleDeleteFile = (fileId: string) => {
    if (confirm(isZh ? '确定要删除此文件吗？' : 'Are you sure you want to delete this file?')) {
      setKnowledgeFiles(knowledgeFiles.filter(f => f.id !== fileId));
    }
  };

  const handlePreviewFile = (file: KnowledgeFile) => {
    console.log('Preview file:', file);
  };

  // ===== 聊天功能 =====
  const handleSendMessage = async () => {
    if (!chatInput.trim() && attachments.length === 0) return;

    const newMessage: ChatMessage = {
      id: Date.now().toString(),
      role: 'user',
      content: chatInput,
      timestamp: new Date(),
      attachments: attachments.length > 0 ? [...attachments] : undefined,
    };

    setChatMessages(prev => [...prev, newMessage]);
    setChatInput('');
    setAttachments([]);
    setIsSending(true);

    setTimeout(() => {
      const response: ChatMessage = {
        id: (Date.now() + 1).toString(),
        role: 'assistant',
        content: isZh
          ? `我理解您的需求。作为 AI 开发助手，我可以帮助您：\n\n1. **代码编写** - 根据您的描述生成代码\n2. **代码审查** - 检查代码质量和潜在问题\n3. **Bug 修复** - 帮助定位和修复错误\n4. **文档生成** - 自动生成技术文档\n\n请告诉我您具体需要什么帮助？`
          : `I understand your needs. As an AI development assistant, I can help you:\n\n1. **Code Writing** - Generate code based on your description\n2. **Code Review** - Check code quality and potential issues\n3. **Bug Fixing** - Help locate and fix errors\n4. **Documentation** - Automatically generate technical docs\n\nWhat specific help do you need?`,
        timestamp: new Date(),
      };
      setChatMessages(prev => [...prev, response]);
      setIsSending(false);
    }, 1500);
  };

  const handleAttachmentClick = () => {
    fileInputRef.current?.click();
  };

  const handleAttachmentSelect = (e: React.ChangeEvent<HTMLInputElement>) => {
    const files = e.target.files;
    if (files) {
      Array.from(files).forEach(file => {
        setAttachments(prev => [...prev, {
          name: file.name,
          type: file.type,
          size: `${(file.size / 1024).toFixed(0)}KB`,
        }]);
      });
    }
    if (fileInputRef.current) {
      fileInputRef.current.value = '';
    }
  };

  const removeAttachment = (index: number) => {
    setAttachments(prev => prev.filter((_, i) => i !== index));
  };

  // ===== 项目选择器过滤 =====
  const filteredProjects = projects.filter(p =>
    p.name.toLowerCase().includes(projectSearch.toLowerCase()) ||
    p.description?.toLowerCase().includes(projectSearch.toLowerCase())
  );

  const currentProjectName = currentProject?.name || (isZh ? '未选择项目' : 'No project selected');

  return (
    <div className="h-full flex flex-col bg-gradient-to-br from-slate-950 via-slate-900 to-slate-950 overflow-hidden">
      {/* 主内容区域 */}
      <div className="flex-1 flex overflow-hidden min-h-0">
        {/* 左侧边栏 */}
        <div className="w-80 bg-slate-900/50 border-r border-white/10 flex flex-col backdrop-blur-xl">
          {/* 项目选择器 */}
          <div className="p-4 border-b border-white/10">
            <Button
              variant="outline"
              className="w-full justify-between h-10 px-3 bg-white/5 border-white/10 text-white hover:bg-white/10 hover:text-white"
              onClick={() => setProjectSelectorOpen(true)}
            >
              <div className="flex items-center space-x-2">
                <FolderOpen className="w-4 h-4 text-blue-500" />
                <span className="text-sm font-medium truncate">{currentProjectName}</span>
              </div>
              <ChevronDown className="w-4 h-4 text-gray-500" />
            </Button>
          </div>

          {/* 模式切换按钮 */}
          <div className="p-4 border-b border-white/10">
            <div className="flex space-x-1">
              <Button
                variant={sidebarMode === 'agents' ? 'default' : 'outline'}
                size="sm"
                className={`flex-1 ${sidebarMode === 'agents' ? 'bg-gradient-to-r from-blue-500 to-purple-500' : 'bg-white/5 border-white/10 text-gray-400 hover:text-white hover:bg-white/10'}`}
                onClick={() => setSidebarMode('agents')}
              >
                <Brain className="w-4 h-4" />
                <span className="ml-1">{isZh ? 'AI代理' : 'AI'}</span>
              </Button>
              <Button
                variant={sidebarMode === 'workflows' ? 'default' : 'outline'}
                size="sm"
                className={`flex-1 ${sidebarMode === 'workflows' ? 'bg-gradient-to-r from-blue-500 to-purple-500' : 'bg-white/5 border-white/10 text-gray-400 hover:text-white hover:bg-white/10'}`}
                onClick={() => setSidebarMode('workflows')}
              >
                <GitBranch className="w-4 h-4" />
                <span className="ml-1">{isZh ? '工作流' : 'Flow'}</span>
              </Button>
              <Button
                variant={sidebarMode === 'knowledge' ? 'default' : 'outline'}
                size="sm"
                className={`flex-1 ${sidebarMode === 'knowledge' ? 'bg-gradient-to-r from-blue-500 to-purple-500' : 'bg-white/5 border-white/10 text-gray-400 hover:text-white hover:bg-white/10'}`}
                onClick={() => setSidebarMode('knowledge')}
              >
                <Database className="w-4 h-4" />
                <span className="ml-1">{isZh ? '知识库' : 'KB'}</span>
              </Button>
            </div>
          </div>

          {/* 内容区域 */}
          <div className="flex-1 p-4 overflow-y-auto scrollbar-invisible min-h-0">
            {/* AI代理列表 */}
            {sidebarMode === 'agents' && (
              <div className="space-y-3">
                <div className="flex items-center justify-between">
                  <h3 className="text-sm font-medium text-white">{isZh ? 'AI代理' : 'AI Agents'}</h3>
                  <Button
                    variant="ghost"
                    size="sm"
                    className="h-7 w-7 p-0 hover:bg-green-500/20 hover:text-green-400"
                    title={isZh ? '新建AI代理' : 'New AI Agent'}
                    onClick={handleCreateAgent}
                  >
                    <Plus className="w-4 h-4" />
                  </Button>
                </div>
                <div className="space-y-2">
                  {agents.map((agent) => (
                    <div key={agent.id} className="group p-3 rounded-lg cursor-pointer hover:bg-white/10 bg-white/5 border border-white/5">
                      <div className="flex items-center space-x-3">
                        <div className={`w-8 h-8 bg-gradient-to-r ${agent.color || 'from-blue-500 to-purple-500'} rounded-full flex items-center justify-center text-white text-sm font-medium`}>
                          {agent.name.charAt(0)}
                        </div>
                        <div className="flex-1 min-w-0">
                          <div className="text-sm font-medium text-white truncate">{agent.name}</div>
                          <div className="text-xs text-gray-400 truncate">{agent.description}</div>
                        </div>
                        <div className="flex items-center space-x-1">
                          <div className={`w-2 h-2 rounded-full ${agent.status === 'online' ? 'bg-green-500' : 'bg-gray-500'}`} />
                          <Button
                            variant="ghost"
                            size="sm"
                            className="h-6 w-6 p-0 opacity-0 group-hover:opacity-100 hover:bg-blue-500/20 hover:text-blue-400 transition-opacity"
                            title={isZh ? '编辑AI代理' : 'Edit AI Agent'}
                            onClick={(e) => { e.stopPropagation(); handleEditAgent(agent); }}
                          >
                            <Edit className="w-3 h-3" />
                          </Button>
                          <Button
                            variant="ghost"
                            size="sm"
                            className="h-6 w-6 p-0 opacity-0 group-hover:opacity-100 hover:bg-red-500/20 hover:text-red-400 transition-opacity"
                            title={isZh ? '删除AI代理' : 'Delete AI Agent'}
                            onClick={(e) => { e.stopPropagation(); handleDeleteAgent(agent.id); }}
                          >
                            <Trash2 className="w-3 h-3" />
                          </Button>
                        </div>
                      </div>
                    </div>
                  ))}
                </div>
              </div>
            )}

            {/* 工作流列表 */}
            {sidebarMode === 'workflows' && (
              <div className="space-y-3">
                <div className="flex items-center justify-between">
                  <h3 className="text-sm font-medium text-white">{isZh ? '运行中的工作流' : 'Running Workflows'}</h3>
                  <Button
                    variant="ghost"
                    size="sm"
                    className="h-7 w-7 p-0 hover:bg-green-500/20 hover:text-green-400"
                    title={isZh ? '新建工作流' : 'New Workflow'}
                    onClick={handleCreateWorkflow}
                  >
                    <Plus className="w-4 h-4" />
                  </Button>
                </div>
                <div className="space-y-2">
                  {workflows.map((workflow) => (
                    <div key={workflow.id} className="group p-3 bg-white/5 border border-white/5 rounded-lg hover:bg-white/10 transition-colors cursor-pointer">
                      <div className="flex items-center justify-between mb-2">
                        <div className="text-sm font-medium text-white truncate flex-1">{workflow.name}</div>
                        <div className="flex items-center space-x-1 ml-2">
                          <div className={`px-2 py-1 rounded-full text-xs ${
                            workflow.status === 'running' ? 'bg-green-500/20 text-green-400' :
                            workflow.status === 'completed' ? 'bg-blue-500/20 text-blue-400' :
                            workflow.status === 'paused' ? 'bg-yellow-500/20 text-yellow-400' :
                            'bg-red-500/20 text-red-400'
                          }`}>
                            {workflow.status === 'running' ? (isZh ? '运行中' : 'Running') :
                             workflow.status === 'completed' ? (isZh ? '已完成' : 'Completed') :
                             workflow.status === 'paused' ? (isZh ? '已暂停' : 'Paused') :
                             (isZh ? '失败' : 'Failed')}
                          </div>
                          <Button
                            variant="ghost"
                            size="sm"
                            className="h-6 w-6 p-0 opacity-0 group-hover:opacity-100 hover:bg-blue-500/20 hover:text-blue-400 transition-opacity"
                            title={isZh ? '编辑工作流' : 'Edit Workflow'}
                            onClick={(e) => { e.stopPropagation(); handleEditWorkflow(workflow.id); }}
                          >
                            <Edit className="w-3 h-3" />
                          </Button>
                          <Button
                            variant="ghost"
                            size="sm"
                            className="h-6 w-6 p-0 opacity-0 group-hover:opacity-100 hover:bg-yellow-500/20 hover:text-yellow-400 transition-opacity"
                            title={workflow.status === 'running' ? (isZh ? '暂停' : 'Pause') : (isZh ? '启动' : 'Start')}
                            onClick={(e) => { e.stopPropagation(); handleToggleWorkflow(workflow.id); }}
                          >
                            {workflow.status === 'running' ? <Minus className="w-3 h-3" /> : <Play className="w-3 h-3" />}
                          </Button>
                          <Button
                            variant="ghost"
                            size="sm"
                            className="h-6 w-6 p-0 opacity-0 group-hover:opacity-100 hover:bg-red-500/20 hover:text-red-400 transition-opacity"
                            title={isZh ? '删除工作流' : 'Delete Workflow'}
                            onClick={(e) => { e.stopPropagation(); handleDeleteWorkflow(workflow.id); }}
                          >
                            <Trash2 className="w-3 h-3" />
                          </Button>
                        </div>
                      </div>
                      <div className="text-xs text-gray-400">
                        {isZh ? '执行次数' : 'Executions'}: {workflow.executions} | {isZh ? '最后运行' : 'Last run'}: {workflow.lastRun}
                      </div>
                    </div>
                  ))}
                </div>
              </div>
            )}

            {/* 知识库列表 */}
            {sidebarMode === 'knowledge' && (
              <div className="space-y-3">
                <div className="flex items-center justify-between">
                  <h3 className="text-sm font-medium text-white">{isZh ? '知识库管理' : 'Knowledge Management'}</h3>
                  <Button
                    variant="ghost"
                    size="sm"
                    className="h-7 w-7 p-0 hover:bg-green-500/20 hover:text-green-400"
                    title={isZh ? '上传文件' : 'Upload File'}
                    onClick={handleFileUpload}
                  >
                    <Plus className="w-4 h-4" />
                  </Button>
                </div>
                <input
                  type="file"
                  ref={fileInputRef}
                  onChange={handleFileSelect}
                  multiple
                  accept=".pdf,.doc,.docx,.txt,.md,.json"
                  className="hidden"
                />
                <div
                  className="border-2 border-dashed border-white/20 rounded-lg p-4 text-center hover:border-white/40 transition-colors cursor-pointer bg-white/5"
                  onClick={handleFileUpload}
                >
                  <div className="text-gray-400 mb-2 text-sm">{isZh ? '点击上传文件' : 'Click to upload files'}</div>
                  <div className="text-xs text-gray-500">{isZh ? '支持 PDF, DOC, TXT 等格式' : 'Supports PDF, DOC, TXT formats'}</div>
                </div>
                <div className="space-y-2">
                  {knowledgeFiles.map((file) => (
                    <div key={file.id} className="group p-3 bg-white/5 border border-white/5 rounded-lg hover:bg-white/10 transition-colors cursor-pointer">
                      <div className="flex items-center justify-between">
                        <div className="flex-1 min-w-0">
                          <div className="text-sm font-medium text-white truncate">{file.name}</div>
                          <div className="text-xs text-gray-400">{file.size} | {file.uploadTime}</div>
                        </div>
                        <div className="flex items-center space-x-1 ml-2">
                          {file.status === 'processing' && <Loader2 className="w-4 h-4 text-blue-400 animate-spin" />}
                          {file.status === 'processed' && <Check className="w-4 h-4 text-green-400" />}
                          <Button
                            variant="ghost"
                            size="sm"
                            className="h-6 w-6 p-0 opacity-0 group-hover:opacity-100 hover:bg-blue-500/20 hover:text-blue-400 transition-opacity"
                            title={isZh ? '预览文件' : 'Preview File'}
                            onClick={(e) => { e.stopPropagation(); handlePreviewFile(file); }}
                          >
                            <FileText className="w-3 h-3" />
                          </Button>
                          <Button
                            variant="ghost"
                            size="sm"
                            className="h-6 w-6 p-0 opacity-0 group-hover:opacity-100 hover:bg-red-500/20 hover:text-red-400 transition-opacity"
                            title={isZh ? '删除文件' : 'Delete File'}
                            onClick={(e) => { e.stopPropagation(); handleDeleteFile(file.id); }}
                          >
                            <Trash2 className="w-3 h-3" />
                          </Button>
                        </div>
                      </div>
                    </div>
                  ))}
                </div>
              </div>
            )}
          </div>

          {/* 输入区域 */}
          <div className="border-t border-white/10 p-2 bg-slate-900/50 flex-shrink-0">
            <div className="relative h-32">
              <div className="relative h-full">
                <textarea
                  value={chatInput}
                  onChange={(e) => setChatInput(e.target.value)}
                  onKeyDown={(e) => { if (e.key === 'Enter' && !e.shiftKey) { e.preventDefault(); handleSendMessage(); } }}
                  placeholder={isZh ? '向AI协调助手描述你的需求...' : 'Describe your needs to the AI coordinator...'}
                  className="w-full h-full px-4 py-4 pr-20 text-sm bg-white/5 border border-white/10 rounded-2xl focus:outline-none focus:ring-2 focus:ring-blue-500 focus:bg-white/10 text-white resize-none transition-all duration-200"
                  style={{ minHeight: '120px', maxHeight: '100%' }}
                />
                <div className="absolute right-2 bottom-2 flex items-center space-x-1">
                  <input
                    type="file"
                    ref={fileInputRef}
                    onChange={handleAttachmentSelect}
                    multiple
                    className="hidden"
                  />
                  <Button
                    variant="ghost"
                    size="sm"
                    className="h-8 w-8 p-0 hover:bg-white/10 rounded-full"
                    title={isZh ? '上传附件' : 'Upload Attachment'}
                    onClick={handleAttachmentClick}
                  >
                    <Paperclip className="w-4 h-4 text-gray-400" />
                  </Button>
                  <Button
                    size="sm"
                    className="h-8 w-8 p-0 rounded-full bg-gradient-to-r from-blue-500 to-purple-500 hover:from-blue-600 hover:to-purple-600 disabled:opacity-50"
                    onClick={handleSendMessage}
                    disabled={isSending || (!chatInput.trim() && attachments.length === 0)}
                  >
                    {isSending ? <Loader2 className="w-4 h-4 text-white animate-spin" /> : <Send className="w-4 h-4 text-white" />}
                  </Button>
                </div>
              </div>
            </div>
            {attachments.length > 0 && (
              <div className="flex flex-wrap gap-1 mt-2">
                {attachments.map((att, idx) => (
                  <div key={idx} className="flex items-center space-x-1 px-2 py-1 bg-white/10 rounded text-xs text-gray-300">
                    <Paperclip className="w-3 h-3" />
                    <span className="truncate max-w-[100px]">{att.name}</span>
                    <button onClick={() => removeAttachment(idx)} className="hover:text-red-400"><X className="w-3 h-3" /></button>
                  </div>
                ))}
              </div>
            )}
          </div>
        </div>

        {/* 主工作区 */}
        <div className="flex-1 relative group min-h-0">
          {/* 浮动工具栏 */}
          <div className="absolute top-4 right-4 z-10">
            <div className="flex items-center space-x-1 bg-slate-900/80 border border-white/10 rounded-xl shadow-lg p-1 backdrop-blur-xl">
              <Button
                variant={workspaceMode === 'chat' ? 'default' : 'ghost'}
                size="sm"
                onClick={() => setWorkspaceMode('chat')}
                className={workspaceMode === 'chat' ? 'bg-gradient-to-r from-blue-500 to-purple-500' : 'text-gray-400 hover:text-white hover:bg-white/10'}
              >
                <Zap className="w-4 h-4 mr-1" />
                {isZh ? '工作台' : 'Workbench'}
              </Button>
              <Button
                variant={workspaceMode === 'coder' ? 'default' : 'ghost'}
                size="sm"
                onClick={handleOpenCoder}
                disabled={runtimeLoading}
                className={workspaceMode === 'coder' ? 'bg-gradient-to-r from-blue-500 to-purple-500' : 'text-gray-400 hover:text-white hover:bg-white/10'}
              >
                <Code className="w-4 h-4 mr-1" />
                {runtimeLoading ? (isZh ? '连接中…' : 'Connecting…') : 'CODER'}
              </Button>
              <Button
                variant={workspaceMode === 'browser' ? 'default' : 'ghost'}
                size="sm"
                onClick={() => setWorkspaceMode('browser')}
                className={workspaceMode === 'browser' ? 'bg-gradient-to-r from-blue-500 to-purple-500' : 'text-gray-400 hover:text-white hover:bg-white/10'}
              >
                <Globe className="w-4 h-4 mr-1" />
                {isZh ? '浏览器' : 'Browser'}
              </Button>
              <Button
                variant={workspaceMode === 'settings' ? 'default' : 'ghost'}
                size="sm"
                onClick={() => setWorkspaceMode('settings')}
                className={workspaceMode === 'settings' ? 'bg-gradient-to-r from-blue-500 to-purple-500' : 'text-gray-400 hover:text-white hover:bg-white/10'}
              >
                <Settings className="w-4 h-4 mr-1" />
                {isZh ? '参数' : 'Settings'}
              </Button>
              {workspaceMode === 'browser' && (
                <>
                  <div className="w-px h-6 bg-white/10 mx-1" />
                  <Button
                    variant={currentDevice === 'desktop' ? 'default' : 'ghost'}
                    size="sm"
                    onClick={() => setCurrentDevice('desktop')}
                    className={currentDevice === 'desktop' ? 'bg-gradient-to-r from-blue-500 to-purple-500' : 'text-gray-400 hover:text-white hover:bg-white/10'}
                  >Desktop</Button>
                  <Button
                    variant={currentDevice === 'tablet' ? 'default' : 'ghost'}
                    size="sm"
                    onClick={() => setCurrentDevice('tablet')}
                    className={currentDevice === 'tablet' ? 'bg-gradient-to-r from-blue-500 to-purple-500' : 'text-gray-400 hover:text-white hover:bg-white/10'}
                  >Tablet</Button>
                  <Button
                    variant={currentDevice === 'mobile' ? 'default' : 'ghost'}
                    size="sm"
                    onClick={() => setCurrentDevice('mobile')}
                    className={currentDevice === 'mobile' ? 'bg-gradient-to-r from-blue-500 to-purple-500' : 'text-gray-400 hover:text-white hover:bg-white/10'}
                  >Mobile</Button>
                </>
              )}
            </div>
          </div>

          {/* 工作台首页 - 聊天模式 */}
          {workspaceMode === 'chat' && (
            <div className="absolute inset-0 flex flex-col bg-slate-900/50">
              {/* AIZC 信息栏 */}
              <div className="border-b border-white/10 p-4 bg-gradient-to-r from-blue-500/10 to-purple-500/10">
                <div className="flex items-center space-x-3">
                  <div className="w-10 h-10 bg-gradient-to-r from-blue-500 to-purple-500 rounded-full flex items-center justify-center text-white text-lg font-bold">AI</div>
                  <div>
                    <div className="text-lg font-semibold text-white">{isZh ? 'AIZC 工作区' : 'AIZC Workspace'}</div>
                    <div className="text-sm text-gray-400">{isZh ? 'AI 驱动的智能开发环境' : 'AI-powered development workspace'}</div>
                  </div>
                  <div className="ml-auto flex items-center space-x-2">
                    <div className={`w-2 h-2 rounded-full ${aizcWorkspace?.url ? 'bg-green-500 animate-pulse' : 'bg-gray-400'}`}></div>
                    <span className="text-xs text-gray-500">{aizcWorkspace?.url ? (isZh ? '运行中' : 'Running') : isZh ? '离线' : 'Offline'}</span>
                    {wsConnected && (
                      <>
                        <div className="w-px h-4 bg-gray-300"></div>
                        <div className="w-2 h-2 rounded-full bg-blue-500 animate-pulse"></div>
                        <span className="text-xs text-blue-600">{isZh ? '实时' : 'Live'}</span>
                      </>
                    )}
                  </div>
                </div>
              </div>

              {/* 聊天消息区域 */}
              <div className="flex-1 p-6 overflow-y-auto scrollbar-invisible min-h-0">
                <div className="max-w-4xl mx-auto space-y-4">
                  {chatMessages.map((msg) => (
                    <div key={msg.id} className={`flex ${msg.role === 'user' ? 'justify-end' : 'justify-start'}`}>
                      <div className={`max-w-[80%] ${msg.role === 'user' ? 'bg-gradient-to-r from-blue-500 to-purple-500' : 'bg-slate-800/80 border border-white/10'} rounded-2xl px-4 py-3`}>
                        <div className={`text-sm ${msg.role === 'user' ? 'text-white' : 'text-gray-200'}`} style={{ whiteSpace: 'pre-wrap' }}>{msg.content}</div>
                        {msg.attachments && msg.attachments.length > 0 && (
                          <div className="flex flex-wrap gap-2 mt-2">
                            {msg.attachments.map((att, idx) => (
                              <div key={idx} className="flex items-center space-x-1 px-2 py-1 bg-white/20 rounded text-xs text-white">
                                <Paperclip className="w-3 h-3" />
                                <span>{att.name}</span>
                              </div>
                            ))}
                          </div>
                        )}
                        <div className={`text-xs mt-1 ${msg.role === 'user' ? 'text-white/70' : 'text-gray-500'}`}>
                          {msg.timestamp.toLocaleTimeString()}
                        </div>
                      </div>
                    </div>
                  ))}
                  {isSending && (
                    <div className="flex justify-start">
                      <div className="bg-slate-800/80 border border-white/10 rounded-2xl px-4 py-3 flex items-center space-x-2">
                        <Loader2 className="w-4 h-4 text-blue-400 animate-spin" />
                        <span className="text-sm text-gray-400">{isZh ? 'AI 正在思考...' : 'AI is thinking...'}</span>
                      </div>
                    </div>
                  )}
                </div>
              </div>
            </div>
          )}

          {/* 浏览器模式 */}
          {workspaceMode === 'browser' && (
            <div className="absolute inset-0 bg-white">
              <BrowserViewport
                project={currentProject as any}
                device={currentDevice}
                onRefresh={() => window.location.reload()}
              />
            </div>
          )}

          {/* CODER 模式 */}
          {workspaceMode === 'coder' && (
            <div className="absolute inset-0 bg-white">
              <div className="h-full w-full relative">
                {coderUrl ? (
                  <>
                    <div className="absolute top-0 left-0 right-0 h-8 bg-slate-900 border-b border-white/10 flex items-center px-4 z-10">
                      <div className="flex items-center space-x-2">
                        <div className="w-2 h-2 bg-green-500 rounded-full animate-pulse"></div>
                        <span className="text-xs text-gray-300">{isZh ? 'CODER 已连接 - 工作目录: /workspace' : 'CODER Connected - Working Directory: /workspace'}</span>
                      </div>
                      <div className="ml-auto text-xs text-gray-500">{isZh ? '项目' : 'Project'}: {currentProject?.name}</div>
                    </div>
                    <iframe
                      src={coderUrl}
                      className="w-full h-full border-0"
                      style={{ marginTop: '32px', height: 'calc(100% - 32px)' }}
                      title="CODER Editor"
                      sandbox="allow-scripts allow-same-origin allow-forms allow-popups allow-popups-to-escape-sandbox allow-downloads"
                      allow="clipboard-read; clipboard-write"
                    />
                  </>
                ) : (
                  <div className="h-full flex items-center justify-center bg-slate-950">
                    <div className="text-center">
                      <Terminal className="w-16 h-16 mx-auto text-blue-500 mb-4" />
                      <h3 className="text-xl font-semibold text-white mb-2">{isZh ? 'CODER 编辑器' : 'CODER Editor'}</h3>
                      <p className="text-gray-400 mb-4">
                        {runtimeLoading ? (isZh ? '正在启动 CODER...' : 'Starting CODER...') : (isZh ? '点击右上角 CODER 按钮启动编辑器' : 'Click CODER button above to start editor')}
                      </p>
                      {runtimeLoading && (
                        <div className="flex items-center justify-center space-x-2">
                          <div className="w-2 h-2 bg-blue-500 rounded-full animate-bounce" style={{ animationDelay: '0ms' }}></div>
                          <div className="w-2 h-2 bg-blue-500 rounded-full animate-bounce" style={{ animationDelay: '150ms' }}></div>
                          <div className="w-2 h-2 bg-blue-500 rounded-full animate-bounce" style={{ animationDelay: '300ms' }}></div>
                        </div>
                      )}
                    </div>
                  </div>
                )}
              </div>
            </div>
          )}

          {/* 参数配置模式 - 玻璃态风格 */}
          {workspaceMode === 'settings' && (
            <div className="absolute inset-0 bg-slate-950 overflow-auto">
              <div className="h-full p-6 space-y-6">
                {/* 模型配置 */}
                <div className="bg-slate-900/50 backdrop-blur-xl rounded-2xl border border-white/10 p-6">
                  <div className="flex items-center gap-3 mb-4">
                    <div className="p-2 rounded-xl bg-gradient-to-r from-blue-500 to-purple-500">
                      <Brain className="w-5 h-5 text-white" />
                    </div>
                    <div>
                      <h2 className="text-lg font-semibold text-white">{isZh ? '模型配置' : 'Model Configuration'}</h2>
                      <p className="text-sm text-gray-400">{isZh ? '为不同功能选择合适的 AI 模型' : 'Select AI models for different functions'}</p>
                    </div>
                  </div>
                  <div className="grid grid-cols-2 gap-4">
                    {Object.entries(aizcConfig.models).map(([key, value]) => (
                      <div key={key} className="space-y-2">
                        <label className="text-sm font-medium text-gray-300 capitalize">{key.replace(/_/g, ' ')}</label>
                        <select
                          value={value}
                          onChange={(e) => setAizcConfig({ ...aizcConfig, models: { ...aizcConfig.models, [key]: e.target.value } })}
                          className="w-full px-3 py-2 text-sm bg-white/5 border border-white/10 rounded-xl focus:outline-none focus:ring-2 focus:ring-blue-500 text-white"
                        >
                          <option value="glm-4.5">GLM-4.5</option>
                          <option value="glm-4.6">GLM-4.6</option>
                          <option value="glm-4.7">GLM-4.7</option>
                          <option value="deepseek-v3">DeepSeek V3</option>
                          <option value="deepseek-v3.2">DeepSeek V3.2</option>
                          <option value="deepseek-r1">DeepSeek R1</option>
                          <option value="kimi-k2">Kimi K2</option>
                          <option value="doubao-1.5-pro-256k">Doubao 1.5 Pro 256K</option>
                          <option value="claude-sonnet">Claude Sonnet</option>
                          <option value="gemini-2.5-flash">Gemini 2.5 Flash</option>
                          <option value="gemini-2.5-pro">Gemini 2.5 Pro</option>
                        </select>
                      </div>
                    ))}
                  </div>
                </div>

                {/* 路由配置 */}
                <div className="bg-slate-900/50 backdrop-blur-xl rounded-2xl border border-white/10 p-6">
                  <div className="flex items-center gap-3 mb-4">
                    <div className="p-2 rounded-xl bg-gradient-to-r from-yellow-500 to-orange-500">
                      <Zap className="w-5 h-5 text-white" />
                    </div>
                    <div>
                      <h2 className="text-lg font-semibold text-white">{isZh ? '路由配置' : 'Routing Configuration'}</h2>
                      <p className="text-sm text-gray-400">{isZh ? '根据延迟要求配置模型路由策略' : 'Configure model routing by latency'}</p>
                    </div>
                  </div>
                  <div className="space-y-4">
                    {Object.entries(aizcConfig.routing).map(([tier, config]) => (
                      <div key={tier} className="border border-white/10 rounded-xl p-4 bg-white/5">
                        <div className="flex items-center justify-between mb-2">
                          <h3 className="font-medium text-white capitalize">{tier} Tier</h3>
                          <span className="text-xs text-gray-400">Max {config.max_latency}ms</span>
                        </div>
                        <div className="text-sm text-gray-400">{isZh ? '模型' : 'Models'}: {config.models.join(', ')}</div>
                      </div>
                    ))}
                  </div>
                </div>

                {/* LLM 默认设置 */}
                <div className="bg-slate-900/50 backdrop-blur-xl rounded-2xl border border-white/10 p-6">
                  <div className="flex items-center gap-3 mb-4">
                    <div className="p-2 rounded-xl bg-gradient-to-r from-gray-500 to-gray-600">
                      <Settings className="w-5 h-5 text-white" />
                    </div>
                    <div>
                      <h2 className="text-lg font-semibold text-white">{isZh ? 'LLM 默认设置' : 'LLM Defaults'}</h2>
                      <p className="text-sm text-gray-400">{isZh ? '配置 LLM 调用的默认参数' : 'Configure default LLM parameters'}</p>
                    </div>
                  </div>
                  <div className="grid grid-cols-2 gap-4 mb-4">
                    <div className="space-y-2">
                      <label className="text-sm font-medium text-gray-300">{isZh ? '默认模型' : 'Default Model'}</label>
                      <input
                        type="text"
                        value={aizcConfig.defaults.llm.model}
                        onChange={(e) => setAizcConfig({ ...aizcConfig, defaults: { ...aizcConfig.defaults, llm: { ...aizcConfig.defaults.llm, model: e.target.value } } })}
                        className="w-full px-3 py-2 text-sm bg-white/5 border border-white/10 rounded-xl focus:outline-none focus:ring-2 focus:ring-blue-500 text-white"
                      />
                    </div>
                    <div className="space-y-2">
                      <label className="text-sm font-medium text-gray-300">{isZh ? '高质量模型' : 'Quality Model'}</label>
                      <input
                        type="text"
                        value={aizcConfig.defaults.llm.quality_model}
                        onChange={(e) => setAizcConfig({ ...aizcConfig, defaults: { ...aizcConfig.defaults, llm: { ...aizcConfig.defaults.llm, quality_model: e.target.value } } })}
                        className="w-full px-3 py-2 text-sm bg-white/5 border border-white/10 rounded-xl focus:outline-none focus:ring-2 focus:ring-blue-500 text-white"
                      />
                    </div>
                  </div>
                  <div className="grid grid-cols-3 gap-4">
                    <div className="space-y-2">
                      <label className="text-sm font-medium text-gray-300">Temperature</label>
                      <input
                        type="number"
                        step="0.1"
                        min="0"
                        max="2"
                        value={aizcConfig.defaults.llm.temperature}
                        onChange={(e) => setAizcConfig({ ...aizcConfig, defaults: { ...aizcConfig.defaults, llm: { ...aizcConfig.defaults.llm, temperature: parseFloat(e.target.value) } } })}
                        className="w-full px-3 py-2 text-sm bg-white/5 border border-white/10 rounded-xl focus:outline-none focus:ring-2 focus:ring-blue-500 text-white"
                      />
                    </div>
                    <div className="space-y-2">
                      <label className="text-sm font-medium text-gray-300">Max Tokens</label>
                      <input
                        type="number"
                        step="256"
                        min="256"
                        max="32768"
                        value={aizcConfig.defaults.llm.max_tokens}
                        onChange={(e) => setAizcConfig({ ...aizcConfig, defaults: { ...aizcConfig.defaults, llm: { ...aizcConfig.defaults.llm, max_tokens: parseInt(e.target.value) } } })}
                        className="w-full px-3 py-2 text-sm bg-white/5 border border-white/10 rounded-xl focus:outline-none focus:ring-2 focus:ring-blue-500 text-white"
                      />
                    </div>
                    <div className="space-y-2">
                      <label className="text-sm font-medium text-gray-300">Stream</label>
                      <select
                        value={aizcConfig.defaults.llm.stream ? 'true' : 'false'}
                        onChange={(e) => setAizcConfig({ ...aizcConfig, defaults: { ...aizcConfig.defaults, llm: { ...aizcConfig.defaults.llm, stream: e.target.value === 'true' } } })}
                        className="w-full px-3 py-2 text-sm bg-white/5 border border-white/10 rounded-xl focus:outline-none focus:ring-2 focus:ring-blue-500 text-white"
                      >
                        <option value="true">{isZh ? '启用' : 'Enabled'}</option>
                        <option value="false">{isZh ? '禁用' : 'Disabled'}</option>
                      </select>
                    </div>
                  </div>
                </div>

                {/* RAG 默认设置 */}
                <div className="bg-slate-900/50 backdrop-blur-xl rounded-2xl border border-white/10 p-6">
                  <div className="flex items-center gap-3 mb-4">
                    <div className="p-2 rounded-xl bg-gradient-to-r from-purple-500 to-pink-500">
                      <Database className="w-5 h-5 text-white" />
                    </div>
                    <div>
                      <h2 className="text-lg font-semibold text-white">{isZh ? 'RAG 默认设置' : 'RAG Defaults'}</h2>
                      <p className="text-sm text-gray-400">{isZh ? '配置检索增强生成的默认参数' : 'Configure RAG default parameters'}</p>
                    </div>
                  </div>
                  <div className="grid grid-cols-3 gap-4">
                    <div className="space-y-2">
                      <label className="text-sm font-medium text-gray-300">Search Limit</label>
                      <input
                        type="number"
                        step="1"
                        min="1"
                        max="50"
                        value={aizcConfig.defaults.rag.search_limit}
                        onChange={(e) => setAizcConfig({ ...aizcConfig, defaults: { ...aizcConfig.defaults, rag: { ...aizcConfig.defaults.rag, search_limit: parseInt(e.target.value) } } })}
                        className="w-full px-3 py-2 text-sm bg-white/5 border border-white/10 rounded-xl focus:outline-none focus:ring-2 focus:ring-blue-500 text-white"
                      />
                    </div>
                    <div className="space-y-2">
                      <label className="text-sm font-medium text-gray-300">Hybrid Search</label>
                      <select
                        value={aizcConfig.defaults.rag.use_hybrid_search ? 'true' : 'false'}
                        onChange={(e) => setAizcConfig({ ...aizcConfig, defaults: { ...aizcConfig.defaults, rag: { ...aizcConfig.defaults.rag, use_hybrid_search: e.target.value === 'true' } } })}
                        className="w-full px-3 py-2 text-sm bg-white/5 border border-white/10 rounded-xl focus:outline-none focus:ring-2 focus:ring-blue-500 text-white"
                      >
                        <option value="true">{isZh ? '启用' : 'Enabled'}</option>
                        <option value="false">{isZh ? '禁用' : 'Disabled'}</option>
                      </select>
                    </div>
                    <div className="space-y-2">
                      <label className="text-sm font-medium text-gray-300">Hybrid Weight</label>
                      <input
                        type="number"
                        step="0.1"
                        min="0"
                        max="1"
                        value={aizcConfig.defaults.rag.hybrid_weight}
                        onChange={(e) => setAizcConfig({ ...aizcConfig, defaults: { ...aizcConfig.defaults, rag: { ...aizcConfig.defaults.rag, hybrid_weight: parseFloat(e.target.value) } } })}
                        className="w-full px-3 py-2 text-sm bg-white/5 border border-white/10 rounded-xl focus:outline-none focus:ring-2 focus:ring-blue-500 text-white"
                      />
                    </div>
                  </div>
                </div>

                {/* 工作流配置 */}
                <div className="bg-slate-900/50 backdrop-blur-xl rounded-2xl border border-white/10 p-6">
                  <div className="flex items-center gap-3 mb-4">
                    <div className="p-2 rounded-xl bg-gradient-to-r from-green-500 to-emerald-500">
                      <GitBranch className="w-5 h-5 text-white" />
                    </div>
                    <div>
                      <h2 className="text-lg font-semibold text-white">{isZh ? '工作流配置' : 'Workflow Configuration'}</h2>
                      <p className="text-sm text-gray-400">{isZh ? '配置工作流执行的默认参数' : 'Configure workflow execution parameters'}</p>
                    </div>
                  </div>
                  <div className="grid grid-cols-3 gap-4">
                    <div className="space-y-2">
                      <label className="text-sm font-medium text-gray-300">{isZh ? '轮询间隔 (秒)' : 'Poll Interval (s)'}</label>
                      <input
                        type="number"
                        step="1"
                        min="1"
                        max="60"
                        value={aizcConfig.defaults.workflow.poll_interval}
                        onChange={(e) => setAizcConfig({ ...aizcConfig, defaults: { ...aizcConfig.defaults, workflow: { ...aizcConfig.defaults.workflow, poll_interval: parseInt(e.target.value) } } })}
                        className="w-full px-3 py-2 text-sm bg-white/5 border border-white/10 rounded-xl focus:outline-none focus:ring-2 focus:ring-blue-500 text-white"
                      />
                    </div>
                    <div className="space-y-2">
                      <label className="text-sm font-medium text-gray-300">{isZh ? '最大等待时间 (秒)' : 'Max Wait (s)'}</label>
                      <input
                        type="number"
                        step="30"
                        min="30"
                        max="3600"
                        value={aizcConfig.defaults.workflow.max_wait}
                        onChange={(e) => setAizcConfig({ ...aizcConfig, defaults: { ...aizcConfig.defaults, workflow: { ...aizcConfig.defaults.workflow, max_wait: parseInt(e.target.value) } } })}
                        className="w-full px-3 py-2 text-sm bg-white/5 border border-white/10 rounded-xl focus:outline-none focus:ring-2 focus:ring-blue-500 text-white"
                      />
                    </div>
                    <div className="space-y-2">
                      <label className="text-sm font-medium text-gray-300">{isZh ? '默认优先级' : 'Default Priority'}</label>
                      <input
                        type="number"
                        step="1"
                        min="1"
                        max="10"
                        value={aizcConfig.defaults.workflow.default_priority}
                        onChange={(e) => setAizcConfig({ ...aizcConfig, defaults: { ...aizcConfig.defaults, workflow: { ...aizcConfig.defaults.workflow, default_priority: parseInt(e.target.value) } } })}
                        className="w-full px-3 py-2 text-sm bg-white/5 border border-white/10 rounded-xl focus:outline-none focus:ring-2 focus:ring-blue-500 text-white"
                      />
                    </div>
                  </div>
                </div>

                {/* 服务端点配置 - 玻璃态风格 */}
                <div className="bg-slate-900/50 backdrop-blur-xl rounded-2xl border border-white/10 p-6">
                  <div className="flex items-center gap-3 mb-4">
                    <div className="p-2 rounded-xl bg-gradient-to-r from-orange-500 to-red-500">
                      <Server className="w-5 h-5 text-white" />
                    </div>
                    <div>
                      <h2 className="text-lg font-semibold text-white">{isZh ? '服务端点配置' : 'Service Endpoints'}</h2>
                      <p className="text-sm text-gray-400">{isZh ? '配置外部服务的连接参数' : 'Configure external service connections'}</p>
                    </div>
                  </div>
                  <div className="space-y-6">
                    {/* LiteLLM */}
                    <div className="border border-white/10 rounded-xl p-4 bg-white/5">
                      <h3 className="font-medium text-white mb-3">LiteLLM</h3>
                      <div className="grid grid-cols-2 gap-4">
                        <div className="space-y-2">
                          <label className="text-sm font-medium text-gray-300">Base URL</label>
                          <input
                            type="text"
                            value={aizcConfig.services.litellm.base_url}
                            onChange={(e) => setAizcConfig({ ...aizcConfig, services: { ...aizcConfig.services, litellm: { ...aizcConfig.services.litellm, base_url: e.target.value } } })}
                            className="w-full px-3 py-2 text-sm bg-white/5 border border-white/10 rounded-xl focus:outline-none focus:ring-2 focus:ring-blue-500 text-white"
                          />
                        </div>
                        <div className="space-y-2">
                          <label className="text-sm font-medium text-gray-300">API Key</label>
                          <input
                            type="password"
                            value={aizcConfig.services.litellm.api_key}
                            onChange={(e) => setAizcConfig({ ...aizcConfig, services: { ...aizcConfig.services, litellm: { ...aizcConfig.services.litellm, api_key: e.target.value } } })}
                            className="w-full px-3 py-2 text-sm bg-white/5 border border-white/10 rounded-xl focus:outline-none focus:ring-2 focus:ring-blue-500 text-white"
                          />
                        </div>
                      </div>
                    </div>
                    {/* R2R */}
                    <div className="border border-white/10 rounded-xl p-4 bg-white/5">
                      <h3 className="font-medium text-white mb-3">R2R</h3>
                      <div className="grid grid-cols-3 gap-4">
                        <div className="space-y-2">
                          <label className="text-sm font-medium text-gray-300">Base URL</label>
                          <input
                            type="text"
                            value={aizcConfig.services.r2r.base_url}
                            onChange={(e) => setAizcConfig({ ...aizcConfig, services: { ...aizcConfig.services, r2r: { ...aizcConfig.services.r2r, base_url: e.target.value } } })}
                            className="w-full px-3 py-2 text-sm bg-white/5 border border-white/10 rounded-xl focus:outline-none focus:ring-2 focus:ring-blue-500 text-white"
                          />
                        </div>
                        <div className="space-y-2">
                          <label className="text-sm font-medium text-gray-300">Username</label>
                          <input
                            type="text"
                            value={aizcConfig.services.r2r.username}
                            onChange={(e) => setAizcConfig({ ...aizcConfig, services: { ...aizcConfig.services, r2r: { ...aizcConfig.services.r2r, username: e.target.value } } })}
                            className="w-full px-3 py-2 text-sm bg-white/5 border border-white/10 rounded-xl focus:outline-none focus:ring-2 focus:ring-blue-500 text-white"
                          />
                        </div>
                        <div className="space-y-2">
                          <label className="text-sm font-medium text-gray-300">Password</label>
                          <input
                            type="password"
                            value={aizcConfig.services.r2r.password}
                            onChange={(e) => setAizcConfig({ ...aizcConfig, services: { ...aizcConfig.services, r2r: { ...aizcConfig.services.r2r, password: e.target.value } } })}
                            className="w-full px-3 py-2 text-sm bg-white/5 border border-white/10 rounded-xl focus:outline-none focus:ring-2 focus:ring-blue-500 text-white"
                          />
                        </div>
                      </div>
                    </div>
                    {/* Hatchet */}
                    <div className="border border-white/10 rounded-xl p-4 bg-white/5">
                      <h3 className="font-medium text-white mb-3">Hatchet</h3>
                      <div className="grid grid-cols-2 gap-4">
                        <div className="space-y-2">
                          <label className="text-sm font-medium text-gray-300">API URL</label>
                          <input
                            type="text"
                            value={aizcConfig.services.hatchet.api_url}
                            onChange={(e) => setAizcConfig({ ...aizcConfig, services: { ...aizcConfig.services, hatchet: { ...aizcConfig.services.hatchet, api_url: e.target.value } } })}
                            className="w-full px-3 py-2 text-sm bg-white/5 border border-white/10 rounded-xl focus:outline-none focus:ring-2 focus:ring-blue-500 text-white"
                          />
                        </div>
                        <div className="space-y-2">
                          <label className="text-sm font-medium text-gray-300">Tenant ID</label>
                          <input
                            type="text"
                            value={aizcConfig.services.hatchet.tenant_id}
                            onChange={(e) => setAizcConfig({ ...aizcConfig, services: { ...aizcConfig.services, hatchet: { ...aizcConfig.services.hatchet, tenant_id: e.target.value } } })}
                            className="w-full px-3 py-2 text-sm bg-white/5 border border-white/10 rounded-xl focus:outline-none focus:ring-2 focus:ring-blue-500 text-white"
                          />
                        </div>
                      </div>
                    </div>
                  </div>
                </div>

                {/* 保存按钮 */}
                <div className="flex justify-end">
                  <Button
                    size="lg"
                    className="bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 hover:from-blue-600 hover:via-purple-600 hover:to-pink-600"
                    onClick={handleSaveConfig}
                  >
                    {isZh ? '保存配置' : 'Save Configuration'}
                  </Button>
                </div>
              </div>
            </div>
          )}
        </div>
      </div>

      {/* 项目选择器对话框 */}
      {projectSelectorOpen && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 backdrop-blur-sm">
          <div className="bg-slate-900/95 border border-white/10 rounded-2xl shadow-2xl w-[500px] max-h-[80vh] overflow-hidden">
            <div className="p-4 border-b border-white/10 flex items-center justify-between">
              <h2 className="text-lg font-semibold text-white">{isZh ? '选择项目' : 'Select Project'}</h2>
              <Button variant="ghost" size="sm" onClick={() => setProjectSelectorOpen(false)} className="text-gray-400 hover:text-white">
                <X className="w-5 h-5" />
              </Button>
            </div>
            <div className="p-4">
              <div className="relative mb-4">
                <Search className="w-4 h-4 absolute left-3 top-1/2 transform -translate-y-1/2 text-gray-400" />
                <input
                  type="text"
                  value={projectSearch}
                  onChange={(e) => setProjectSearch(e.target.value)}
                  placeholder={isZh ? '搜索项目...' : 'Search projects...'}
                  className="w-full pl-9 pr-4 py-2 text-sm bg-white/5 border border-white/10 rounded-xl focus:outline-none focus:ring-2 focus:ring-blue-500 text-white"
                />
              </div>
              <div className="space-y-2 max-h-[400px] overflow-y-auto">
                {filteredProjects.length === 0 ? (
                  <div className="text-center text-gray-500 py-8">{isZh ? '没有找到项目' : 'No projects found'}</div>
                ) : (
                  filteredProjects.map((project) => (
                    <div
                      key={project.id}
                      className={`p-3 rounded-xl cursor-pointer transition-colors ${currentProject?.id === project.id ? 'bg-blue-500/20 border border-blue-500/30' : 'hover:bg-white/5 border border-transparent'}`}
                      onClick={() => { setCurrentProject(project); setProjectSelectorOpen(false); }}
                    >
                      <div className="flex items-center justify-between">
                        <div>
                          <div className="font-medium text-white">{project.name}</div>
                          <div className="text-sm text-gray-400">{project.description || (isZh ? '暂无描述' : 'No description')}</div>
                        </div>
                        {currentProject?.id === project.id && <Check className="w-5 h-5 text-blue-500" />}
                      </div>
                    </div>
                  ))
                )}
              </div>
            </div>
            <div className="p-4 border-t border-white/10">
              <Button
                className="w-full bg-gradient-to-r from-blue-500 to-purple-500 hover:from-blue-600 hover:to-purple-600"
                onClick={() => { navigation.push('/console/projects/create'); setProjectSelectorOpen(false); }}
              >
                <Plus className="w-4 h-4 mr-2" />
                {isZh ? '新建项目' : 'New Project'}
              </Button>
            </div>
          </div>
        </div>
      )}

      {/* Agent 对话框 */}
      <AgentDialog
        open={agentDialogOpen}
        onOpenChange={setAgentDialogOpen}
        agent={editingAgent}
        projectId={currentProject?.id || null}
        onSuccess={() => handleAgentSuccess()}
      />
    </div>
  );
}
