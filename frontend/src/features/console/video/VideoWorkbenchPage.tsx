/**
 * 视频工作台 - 开发工作台模式重构
 * 完全参考 WorkspaceHomePage 的设计结构
 */

import { useState, useRef, useEffect } from 'react';
import { useToast } from '@/hooks/use-toast';
import { useLanguage } from '@/context/LanguageContext';
import {
  Video,
  Film,
  Clapperboard,
  Bot,
  Plus,
  Send,
  Paperclip,
  Mic,
  MoreVertical,
  Trash2,
  Play,
  Pause,
  Settings,
  User,
  Sparkles,
  Search,
  Clock,
  Music,
  Type,
  Wand2,
  Image,
  Scissors,
  Volume2,
  Palette,
  Layers,
  FileVideo,
  Youtube,
  Share2,
  Download,
  Eye,
  Code,
  Globe,
  Brain,
  Database,
  GitBranch,
  FolderOpen,
  Terminal,
  Users,
  Library,
  BookOpen,
  Workflow,
  Lightbulb,
  FileText,
  PieChart,
  Zap,
  Minus,
  Check,
  Loader2,
  Edit,
  ChevronDown,
  UploadCloud,
  Heart,
  Smartphone,
} from 'lucide-react';
import { VPhoneControlCard } from '../vphone/components/VPhoneControlCard';
import { Switch } from '@/components/ui/switch';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';
import { Badge } from '@/components/ui/badge';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { motion, AnimatePresence } from 'framer-motion';
import { PublishAgentDialog } from '../agent-market/components/PublishAgentDialog';

// 状态类型定义
type SidebarMode = 'agents' | 'workflows' | 'knowledge';
type RightSidebarMode = 'team' | 'resources' | 'data';
type WorkspaceMode = 'chat' | 'coder' | 'browser' | 'settings' | 'vphone';

// 视频项目类型
interface VideoProject {
  id: string;
  name: string;
  description?: string;
  status: 'editing' | 'rendering' | 'completed' | 'published';
  createdAt: string;
  updatedAt: string;
  duration?: number;
  thumbnail?: string;
  views?: number;
  likes?: number;
}

// 消息类型
interface Message {
  id: string;
  role: 'user' | 'assistant';
  content: string;
  timestamp: string;
  agentName?: string;
  agentAvatar?: string;
  attachments?: Attachment[];
}

interface Attachment {
  type: 'video' | 'script' | 'image' | 'audio';
  title: string;
  data?: any;
}

// AI Agent类型
interface AIAgent {
  id: string;
  name: string;
  role: string;
  description: string;
  avatar: string;
  color: string;
  status: 'online' | 'busy' | 'offline';
  capabilities: string[];
}

// 视频素材
interface VideoClip {
  id: string;
  name: string;
  duration: string;
  thumbnail: string;
  type: 'ai-generated' | 'uploaded' | 'stock';
}

// 工作流类型
interface Workflow {
  id: string;
  name: string;
  status: 'running' | 'completed' | 'paused' | 'failed';
  executions: number;
  lastRun: string;
  description: string;
}

// 知识库文件类型
interface KnowledgeFile {
  id: string;
  name: string;
  size: string;
  uploadTime: string;
  type: string;
  status: 'processing' | 'processed';
}

export function VideoWorkbenchPage() {
  const { isZh } = useLanguage();
  const { toast } = useToast();
  const messagesEndRef = useRef<HTMLDivElement>(null);

  // 侧边栏模式状态
  const [sidebarMode, setSidebarMode] = useState<SidebarMode>('agents');
  const [rightSidebarMode, setRightSidebarMode] = useState<RightSidebarMode>('team');
  const [workspaceMode, setWorkspaceMode] = useState<WorkspaceMode>('chat');

  // 项目状态
  const [projects, setProjects] = useState<VideoProject[]>([
    {
      id: '1',
      name: isZh ? 'AI产品介绍视频' : 'AI Product Promo',
      description: isZh ? '展示新AI功能的宣传视频' : 'Promotional video showcasing new AI features',
      status: 'editing',
      createdAt: '2026-03-20',
      updatedAt: '2026-03-22',
      duration: 120,
      views: 0,
      likes: 0
    },
    {
      id: '2',
      name: isZh ? '教程：量化交易策略' : 'Tutorial: Quant Trading',
      description: isZh ? '入门量化交易的完整教程' : 'Complete beginner guide to quantitative trading',
      status: 'completed',
      createdAt: '2026-03-18',
      updatedAt: '2026-03-21',
      duration: 1800,
      views: 1250,
      likes: 89
    },
    {
      id: '3',
      name: isZh ? '短视频：市场分析' : 'Short: Market Analysis',
      description: isZh ? '每日市场快速分析' : 'Daily market quick analysis',
      status: 'published',
      createdAt: '2026-03-15',
      updatedAt: '2026-03-22',
      duration: 60,
      views: 5600,
      likes: 234
    }
  ]);

  const [selectedProject, setSelectedProject] = useState<VideoProject | null>(projects[0]);
  const [messages, setMessages] = useState<Message[]>([
    {
      id: '1',
      role: 'assistant',
      content: isZh
        ? '你好！我是你的视频制作AI团队。我可以帮你：\n1. 🎬 生成创意视频脚本\n2. ✂️ 智能剪辑和拼接\n3. 🎙️ AI配音和字幕生成\n4. ✨ 添加特效和转场\n\n请告诉我你想制作什么类型的视频？'
        : 'Hello! I am your video production AI team. I can help you:\n1. 🎬 Generate creative video scripts\n2. ✂️ Smart editing and splicing\n3. 🎙️ AI voiceover and subtitle generation\n4. ✨ Add effects and transitions\n\nWhat type of video would you like to create?',
      timestamp: new Date().toISOString(),
      agentName: isZh ? '视频导演' : 'Video Director',
      agentAvatar: '🎬'
    }
  ]);
  const [inputMessage, setInputMessage] = useState('');
  const [isTyping, setIsTyping] = useState(false);
  const [createDialogOpen, setCreateDialogOpen] = useState(false);
  const [newProjectName, setNewProjectName] = useState('');
  const [newProjectDesc, setNewProjectDesc] = useState('');

  // 发布Agent对话框状态
  const [publishDialogOpen, setPublishDialogOpen] = useState(false);

  // 工作流状态
  const [workflows, setWorkflows] = useState<Workflow[]>([
    { id: '1', name: isZh ? '自动剪辑流程' : 'Auto Editing Workflow', status: 'running', executions: 12, lastRun: isZh ? '5分钟前' : '5m ago', description: isZh ? '自动识别精彩片段并剪辑' : 'Auto detect highlights and edit' },
    { id: '2', name: isZh ? '批量渲染流程' : 'Batch Render Workflow', status: 'completed', executions: 8, lastRun: isZh ? '1小时前' : '1h ago', description: isZh ? '批量导出多种格式视频' : 'Batch export multiple formats' },
    { id: '3', name: isZh ? '智能配音流程' : 'Smart Dubbing Workflow', status: 'paused', executions: 3, lastRun: isZh ? '2小时前' : '2h ago', description: isZh ? 'AI自动配音和多语言翻译' : 'AI auto dubbing and translation' },
  ]);

  // 知识库文件状态
  const [knowledgeFiles, setKnowledgeFiles] = useState<KnowledgeFile[]>([
    { id: '1', name: isZh ? '拍摄技巧手册.pdf' : 'Filming Techniques.pdf', size: '2.3MB', uploadTime: isZh ? '1天前' : '1d ago', type: 'pdf', status: 'processed' },
    { id: '2', name: isZh ? '剪辑模板库.docx' : 'Editing Templates.docx', size: '1.8MB', uploadTime: isZh ? '2天前' : '2d ago', type: 'docx', status: 'processed' },
    { id: '3', name: isZh ? '音效素材清单.txt' : 'Sound Effects List.txt', size: '456KB', uploadTime: isZh ? '3天前' : '3d ago', type: 'txt', status: 'processed' },
  ]);

  // 文件输入引用
  const fileInputRef = useRef<HTMLInputElement>(null);

  // AI Agents
  const agents: AIAgent[] = [
    {
      id: '1',
      name: isZh ? '视频导演' : 'Video Director',
      role: isZh ? '脚本策划' : 'Script Planning',
      description: isZh ? '视频创意策划和脚本编写' : 'Video creative planning and script writing',
      avatar: '🎬',
      color: 'from-red-500 to-pink-500',
      status: 'online',
      capabilities: [isZh ? '脚本生成' : 'Script Gen', isZh ? '创意策划' : 'Creative', isZh ? '分镜设计' : 'Storyboard']
    },
    {
      id: '2',
      name: isZh ? '剪辑师' : 'Video Editor',
      role: isZh ? '视频剪辑' : 'Video Editing',
      description: isZh ? '专业视频剪辑和后期制作' : 'Professional video editing and post-production',
      avatar: '✂️',
      color: 'from-pink-500 to-rose-500',
      status: 'online',
      capabilities: [isZh ? '智能剪辑' : 'Smart Edit', isZh ? '转场效果' : 'Transitions', isZh ? '色彩校正' : 'Color Grading']
    },
    {
      id: '3',
      name: isZh ? '配音师' : 'Voice Artist',
      role: isZh ? '配音合成' : 'Voice Synthesis',
      description: isZh ? 'AI配音和音频处理' : 'AI voiceover and audio processing',
      avatar: '🎙️',
      color: 'from-rose-500 to-red-400',
      status: 'online',
      capabilities: [isZh ? 'AI配音' : 'AI Voice', isZh ? '多语言' : 'Multilingual', isZh ? '音效处理' : 'Audio FX']
    },
    {
      id: '4',
      name: isZh ? '特效师' : 'VFX Artist',
      role: isZh ? '视觉特效' : 'Visual Effects',
      description: isZh ? '特效制作和动画设计' : 'Special effects and animation design',
      avatar: '✨',
      color: 'from-red-400 to-orange-500',
      status: 'busy',
      capabilities: [isZh ? '动态图形' : 'Motion GFX', isZh ? '3D动画' : '3D Animation', isZh ? '粒子效果' : 'Particles']
    }
  ];

  // 视频素材库
  const clips: VideoClip[] = [
    { id: '1', name: isZh ? '开场动画模板' : 'Intro Template', duration: '0:05', thumbnail: '🎬', type: 'ai-generated' },
    { id: '2', name: isZh ? '科技背景' : 'Tech Background', duration: '0:15', thumbnail: '🖥️', type: 'stock' },
    { id: '3', name: isZh ? '数据可视化' : 'Data Visualization', duration: '0:30', thumbnail: '📊', type: 'ai-generated' },
    { id: '4', name: isZh ? '用户录屏' : 'User Recording', duration: '2:45', thumbnail: '👤', type: 'uploaded' },
    { id: '5', name: isZh ? '产品演示' : 'Product Demo', duration: '1:20', thumbnail: '📱', type: 'uploaded' }
  ];

  // 滚动到底部
  const scrollToBottom = () => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  };

  useEffect(() => {
    scrollToBottom();
  }, [messages]);

  // 发送消息
  const handleSendMessage = async () => {
    if (!inputMessage.trim()) return;

    const userMessage: Message = {
      id: Date.now().toString(),
      role: 'user',
      content: inputMessage,
      timestamp: new Date().toISOString()
    };

    setMessages(prev => [...prev, userMessage]);
    setInputMessage('');
    setIsTyping(true);

    // 模拟AI响应
    setTimeout(() => {
      let response = '';
      const lowerInput = inputMessage.toLowerCase();

      if (lowerInput.includes('product') || lowerInput.includes('产品') || lowerInput.includes('intro')) {
        response = isZh
          ? '我来为您策划一个产品介绍视频！\n\n**脚本大纲：**\n1. 开场（5秒）：震撼的动画特效，展示品牌Logo\n2. 痛点引入（15秒）：当前市场问题展示\n3. 产品亮点（30秒）：3个核心功能演示\n4. 用户证言（20秒）：客户好评展示\n5. CTA结尾（10秒）：行动号召\n\n预计时长：80秒\n建议风格：科技感 + 现代简约\n\n我现在可以为您生成详细的视频脚本，需要吗？'
          : 'Let me plan a product introduction video for you!\n\n**Script Outline:**\n1. Opening (5s): Stunning animation, brand logo\n2. Pain Point (15s): Current market problems\n3. Product Highlights (30s): 3 core features demo\n4. Testimonials (20s): Customer reviews\n5. CTA Ending (10s): Call to action\n\nExpected duration: 80s\nStyle: Tech + Modern minimalist\n\nI can generate the detailed script now. Shall I proceed?';
      } else if (lowerInput.includes('script') || lowerInput.includes('脚本')) {
        response = isZh
          ? '🎬 **视频脚本已生成**\n\n**场景1 - 开场**\n画面：深色背景，粒子动画汇聚成Logo\n配音："在数字化转型的浪潮中..."\n音乐：激昂电子音乐\n\n**场景2 - 产品展示**\n画面：产品界面录屏 + 动态标注\n配音："我们的AI解决方案，让复杂变得简单"\n\n（还有8个场景，总计120秒）\n\n您想要我生成具体的配音稿和分镜设计吗？'
          : '🎬 **Video Script Generated**\n\n**Scene 1 - Opening**\nVisual: Dark background, particles forming logo\nVoice: "In the wave of digital transformation..."\nMusic: Inspiring electronic\n\n**Scene 2 - Product Demo**\nVisual: Screen recording with dynamic annotations\nVoice: "Our AI solution makes the complex simple"\n\n(8 more scenes, total 120s)\n\nWould you like me to generate the voiceover script and storyboard?';
      } else {
        response = isZh
          ? '好的！我来帮您制作这个视频。\n\n**制作建议：**\n• 视频类型：适合短视频平台（抖音/TikTok）\n• 最佳时长：60-90秒\n• 推荐比例：9:16 竖屏\n• AI配音：中文女声，专业风格\n\n我可以帮您：\n1. 生成完整脚本\n2. 智能剪辑素材\n3. 添加字幕和配音\n4. 输出高清视频\n\n请告诉我您想从哪一步开始？'
          : 'Great! Let me help you create this video.\n\n**Production Suggestions:**\n• Video type: Short-form for TikTok/Reels\n• Best duration: 60-90 seconds\n• Aspect ratio: 9:16 vertical\n• AI Voice: Professional female voice\n\nI can help you:\n1. Generate complete script\n2. Smart editing of materials\n3. Add subtitles and voiceover\n4. Export HD video\n\nWhich step would you like to start with?';
      }

      const aiMessage: Message = {
        id: (Date.now() + 1).toString(),
        role: 'assistant',
        content: response,
        timestamp: new Date().toISOString(),
        agentName: isZh ? '视频导演' : 'Video Director',
        agentAvatar: '🎬'
      };

      setMessages(prev => [...prev, aiMessage]);
      setIsTyping(false);
    }, 1500);
  };

  // 创建新项目
  const handleCreateProject = () => {
    if (!newProjectName.trim()) {
      toast({
        title: isZh ? '请输入项目名称' : 'Please enter project name',
        variant: 'destructive'
      });
      return;
    }

    const newProject: VideoProject = {
      id: Date.now().toString(),
      name: newProjectName,
      description: newProjectDesc,
      status: 'editing',
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString(),
      duration: 0,
      views: 0,
      likes: 0
    };

    setProjects([newProject, ...projects]);
    setSelectedProject(newProject);
    setCreateDialogOpen(false);
    setNewProjectName('');
    setNewProjectDesc('');

    toast({
      title: isZh ? '项目创建成功' : 'Project created',
      description: `${newProject.name} ${isZh ? '已创建' : 'has been created'}`
    });
  };

  // 删除项目
  const handleDeleteProject = (id: string) => {
    setProjects(prev => prev.filter(p => p.id !== id));
    if (selectedProject?.id === id) {
      setSelectedProject(projects.length > 1 ? projects.find(p => p.id !== id) || null : null);
    }
  };

  // 格式化时间
  const formatTime = (timestamp: string) => {
    return new Date(timestamp).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
  };

  const formatDuration = (seconds: number) => {
    const mins = Math.floor(seconds / 60);
    const secs = seconds % 60;
    return `${mins}:${secs.toString().padStart(2, '0')}`;
  };

  const totalProjects = projects.length;
  const completedProjects = projects.filter(p => p.status === 'completed' || p.status === 'published').length;
  const totalViews = projects.reduce((sum, p) => sum + (p.views || 0), 0);

  // ===== 工作流功能 =====
  const handleCreateWorkflow = () => {
    const newWorkflow: Workflow = {
      id: Date.now().toString(),
      name: isZh ? '新工作流' : 'New Workflow',
      status: 'paused',
      executions: 0,
      lastRun: isZh ? '从未' : 'Never',
      description: isZh ? '新建的工作流' : 'Newly created workflow'
    };
    setWorkflows([...workflows, newWorkflow]);
    toast({ title: isZh ? '工作流创建成功' : 'Workflow created' });
  };

  const handleEditWorkflow = (workflowId: string) => {
    toast({ title: isZh ? '编辑工作流' : 'Edit workflow', description: workflowId });
  };

  const handleToggleWorkflow = (workflowId: string) => {
    setWorkflows(workflows.map(w => {
      if (w.id === workflowId) {
        return { ...w, status: w.status === 'running' ? 'paused' : 'running' };
      }
      return w;
    }));
  };

  const handleDeleteWorkflow = (workflowId: string) => {
    if (confirm(isZh ? '确定要删除此工作流吗？' : 'Are you sure?')) {
      setWorkflows(workflows.filter(w => w.id !== workflowId));
      toast({ title: isZh ? '工作流已删除' : 'Workflow deleted' });
    }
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
          size: `${(file.size / 1024 / 1024).toFixed(1)}MB`,
          uploadTime: isZh ? '刚刚' : 'Just now',
          type: file.name.split('.').pop() || 'unknown',
          status: 'processing'
        };
        setKnowledgeFiles(prev => [newFile, ...prev]);
        setTimeout(() => {
          setKnowledgeFiles(prev => prev.map(f => f.id === newFile.id ? { ...f, status: 'processed' } : f));
        }, 2000);
      });
      toast({ title: isZh ? '文件上传成功' : 'File uploaded' });
    }
    if (fileInputRef.current) {
      fileInputRef.current.value = '';
    }
  };

  const handlePreviewFile = (file: KnowledgeFile) => {
    toast({ title: isZh ? '预览文件' : 'Preview file', description: file.name });
  };

  const handleDeleteFile = (fileId: string) => {
    if (confirm(isZh ? '确定要删除此文件吗？' : 'Are you sure?')) {
      setKnowledgeFiles(knowledgeFiles.filter(f => f.id !== fileId));
      toast({ title: isZh ? '文件已删除' : 'File deleted' });
    }
  };

  // 左侧边栏内容渲染
  const renderLeftSidebarContent = () => {
    switch (sidebarMode) {
      case 'agents':
        return (
          <div className="flex-1 p-4 overflow-y-auto scrollbar-invisible min-h-0">
            <div className="space-y-3">
              <div className="flex items-center justify-between">
                <h3 className="text-sm font-medium text-white">{isZh ? 'AI代理' : 'AI Agents'}</h3>
                <Button
                  variant="ghost"
                  size="sm"
                  className="h-7 w-7 p-0 hover:bg-red-500/20 hover:text-red-400"
                  title={isZh ? '新建AI代理' : 'New AI Agent'}
                  onClick={() => toast({ title: isZh ? '新建AI代理' : 'New AI Agent' })}
                >
                  <Plus className="w-4 h-4" />
                </Button>
              </div>
              <div className="space-y-2">
                {agents.map((agent) => (
                  <div key={agent.id} className="group p-3 rounded-lg cursor-pointer hover:bg-white/10 bg-white/5 border border-white/5">
                    <div className="flex items-center space-x-3">
                      <div className={`w-8 h-8 bg-gradient-to-r ${agent.color} rounded-full flex items-center justify-center text-white text-sm font-medium`}>
                        {agent.avatar}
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
                          className="h-6 w-6 p-0 opacity-0 group-hover:opacity-100 hover:bg-red-500/20 hover:text-red-400 transition-opacity"
                          title={isZh ? '编辑AI代理' : 'Edit AI Agent'}
                          onClick={(e) => { e.stopPropagation(); toast({ title: isZh ? '编辑AI代理' : 'Edit AI Agent' }); }}
                        >
                          <Edit className="w-3 h-3" />
                        </Button>
                        <Button
                          variant="ghost"
                          size="sm"
                          className="h-6 w-6 p-0 opacity-0 group-hover:opacity-100 hover:bg-red-500/20 hover:text-red-400 transition-opacity"
                          title={isZh ? '删除AI代理' : 'Delete AI Agent'}
                          onClick={(e) => { e.stopPropagation(); toast({ title: isZh ? '删除AI代理' : 'Delete AI Agent' }); }}
                        >
                          <Trash2 className="w-3 h-3" />
                        </Button>
                      </div>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          </div>
        );
      case 'workflows':
        return (
          <div className="flex-1 p-4 overflow-y-auto scrollbar-invisible min-h-0">
            <div className="space-y-3">
              <div className="flex items-center justify-between">
                <h3 className="text-sm font-medium text-white">{isZh ? '运行中的工作流' : 'Running Workflows'}</h3>
                <Button
                  variant="ghost"
                  size="sm"
                  className="h-7 w-7 p-0 hover:bg-red-500/20 hover:text-red-400"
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
                          className="h-6 w-6 p-0 opacity-0 group-hover:opacity-100 hover:bg-red-500/20 hover:text-red-400 transition-opacity"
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
          </div>
        );
      case 'knowledge':
        return (
          <div className="flex-1 p-4 overflow-y-auto scrollbar-invisible min-h-0">
            <div className="space-y-3">
              <div className="flex items-center justify-between">
                <h3 className="text-sm font-medium text-white">{isZh ? '知识库管理' : 'Knowledge Management'}</h3>
                <Button
                  variant="ghost"
                  size="sm"
                  className="h-7 w-7 p-0 hover:bg-red-500/20 hover:text-red-400"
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
                        {file.status === 'processing' && <Loader2 className="w-4 h-4 text-red-400 animate-spin" />}
                        {file.status === 'processed' && <Check className="w-4 h-4 text-green-400" />}
                        <Button
                          variant="ghost"
                          size="sm"
                          className="h-6 w-6 p-0 opacity-0 group-hover:opacity-100 hover:bg-red-500/20 hover:text-red-400 transition-opacity"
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
          </div>
        );
    }
  };

  // 右侧边栏内容渲染
  const renderRightSidebarContent = () => {
    switch (rightSidebarMode) {
      case 'team':
        return (
          <div className="flex-1 overflow-y-auto scrollbar-thin scrollbar-thumb-white/10 scrollbar-track-transparent hover:scrollbar-thumb-white/20 min-h-0 p-4">
            <div className="space-y-2">
              {agents.map((agent, index) => (
                <motion.div
                  key={agent.id}
                  initial={{ opacity: 0, x: 10 }}
                  animate={{ opacity: 1, x: 0 }}
                  transition={{ duration: 0.3, delay: index * 0.1 }}
                  className="flex items-center gap-3 p-2 rounded-xl bg-slate-800/30 hover:bg-slate-800/50 transition-all duration-300 border border-white/5 cursor-pointer group"
                >
                  <div className={`w-10 h-10 rounded-xl bg-gradient-to-br ${agent.color} flex items-center justify-center text-white text-lg shadow-lg group-hover:scale-110 transition-transform duration-300`}>
                    {agent.avatar}
                  </div>
                  <div className="flex-1 min-w-0">
                    <div className="flex items-center gap-2">
                      <span className="font-medium text-sm text-white">{agent.name}</span>
                      <span className={`w-2 h-2 rounded-full shadow-[0_0_8px_rgba(74,222,128,0.6)] ${
                        agent.status === 'online' ? 'bg-green-400 animate-pulse' :
                        agent.status === 'busy' ? 'bg-yellow-400 shadow-[0_0_8px_rgba(250,204,21,0.6)]' : 'bg-gray-400'
                      }`} />
                    </div>
                    <p className="text-xs text-gray-400 truncate">{agent.description}</p>
                  </div>
                </motion.div>
              ))}
            </div>
          </div>
        );
      case 'resources':
        return (
          <div className="flex-1 overflow-y-auto scrollbar-thin scrollbar-thumb-white/10 scrollbar-track-transparent hover:scrollbar-thumb-white/20 min-h-0 p-4">
            <div className="space-y-2">
              {clips.map((clip, index) => (
                <motion.div
                  key={clip.id}
                  initial={{ opacity: 0, y: 5 }}
                  animate={{ opacity: 1, y: 0 }}
                  transition={{ duration: 0.3, delay: index * 0.05 }}
                  className="flex items-center gap-3 p-2 rounded-lg bg-slate-800/20 border border-white/5 hover:bg-slate-800/40 hover:border-pink-500/20 transition-all duration-300 cursor-pointer group"
                >
                  <div className="w-12 h-8 rounded bg-gradient-to-br from-slate-700 to-slate-800 flex items-center justify-center text-lg border border-white/5 group-hover:border-pink-500/30 transition-colors">
                    {clip.thumbnail}
                  </div>
                  <div className="flex-1 min-w-0">
                    <p className="text-sm text-white truncate group-hover:text-pink-400 transition-colors">{clip.name}</p>
                    <p className="text-xs text-gray-500">{clip.duration}</p>
                  </div>
                  <Badge variant="outline" className="text-xs border-white/10 text-gray-400">
                    {clip.type === 'ai-generated' && (isZh ? 'AI生成' : 'AI')}
                    {clip.type === 'uploaded' && (isZh ? '上传' : 'Upload')}
                    {clip.type === 'stock' && (isZh ? '素材' : 'Stock')}
                  </Badge>
                </motion.div>
              ))}
            </div>
          </div>
        );
      case 'data':
        return (
          <div className="flex-1 overflow-y-auto scrollbar-thin scrollbar-thumb-white/10 scrollbar-track-transparent hover:scrollbar-thumb-white/20 min-h-0 p-4">
            <div className="space-y-3">
              <div className="p-3 rounded-xl bg-gradient-to-br from-slate-800/50 to-slate-900/50 border border-white/10">
                <p className="text-xs text-gray-400">{isZh ? '项目状态' : 'Project Status'}</p>
                <div className="mt-2">
                  <div className="flex justify-between text-sm mb-1">
                    <span className="text-white">{isZh ? '编辑中' : 'Editing'}</span>
                    <span className="text-pink-400">{projects.filter(p => p.status === 'editing').length}</span>
                  </div>
                  <div className="flex justify-between text-sm mb-1">
                    <span className="text-white">{isZh ? '渲染中' : 'Rendering'}</span>
                    <span className="text-yellow-400">{projects.filter(p => p.status === 'rendering').length}</span>
                  </div>
                  <div className="flex justify-between text-sm mb-1">
                    <span className="text-white">{isZh ? '已完成' : 'Completed'}</span>
                    <span className="text-green-400">{projects.filter(p => p.status === 'completed').length}</span>
                  </div>
                  <div className="flex justify-between text-sm">
                    <span className="text-white">{isZh ? '已发布' : 'Published'}</span>
                    <span className="text-cyan-400">{projects.filter(p => p.status === 'published').length}</span>
                  </div>
                </div>
              </div>
              <div className="p-3 rounded-xl bg-gradient-to-br from-slate-800/50 to-slate-900/50 border border-white/10">
                <p className="text-xs text-gray-400">{isZh ? '播放统计' : 'View Statistics'}</p>
                <p className="text-2xl font-bold text-white mt-1">{totalViews.toLocaleString()}</p>
                <p className="text-xs text-gray-500">{isZh ? '总播放量' : 'Total Views'}</p>
              </div>
              <div className="p-3 rounded-xl bg-gradient-to-br from-slate-800/50 to-slate-900/50 border border-white/10">
                <p className="text-xs text-gray-400">{isZh ? '完成率' : 'Completion Rate'}</p>
                <div className="flex items-center gap-2 mt-2">
                  <div className="flex-1 h-2 bg-slate-700 rounded-full overflow-hidden">
                    <div
                      className="h-full bg-gradient-to-r from-red-500 to-pink-500 rounded-full"
                      style={{ width: `${(completedProjects / totalProjects) * 100}%` }}
                    />
                  </div>
                  <span className="text-sm text-white">{Math.round((completedProjects / totalProjects) * 100)}%</span>
                </div>
              </div>
            </div>
          </div>
        );
    }
  };

  return (
    <div className="h-full flex flex-col bg-gradient-to-br from-slate-950 via-slate-900 to-slate-950 overflow-hidden">
      {/* 主内容区域 */}
      <div className="flex-1 flex overflow-hidden min-h-0">
        {/* 左侧边栏 - 固定宽度 320px (w-80) */}
        <motion.div
          initial={{ opacity: 0, x: -20 }}
          animate={{ opacity: 1, x: 0 }}
          transition={{ duration: 0.5 }}
          className="w-80 bg-slate-900/50 border-r border-white/10 flex flex-col backdrop-blur-xl"
        >
          {/* 项目选择器 */}
          <div className="p-4 border-b border-white/10 space-y-2">
            <Button
              variant="outline"
              className="w-full justify-between h-10 px-3 bg-white/5 border-white/10 text-white hover:bg-white/10 hover:text-white"
              onClick={() => toast({ title: isZh ? '选择项目' : 'Select Project' })}
            >
              <div className="flex items-center space-x-2">
                <FolderOpen className="w-4 h-4 text-red-500" />
                <span className="text-sm font-medium truncate">{selectedProject?.name || (isZh ? '未选择项目' : 'No project selected')}</span>
              </div>
              <ChevronDown className="w-4 h-4 text-gray-500" />
            </Button>
            {selectedProject && (
              <Button
                variant="outline"
                onClick={() => setPublishDialogOpen(true)}
                className="w-full bg-white/5 border-white/10 text-gray-300 hover:text-white hover:bg-white/10"
              >
                <UploadCloud className="w-4 h-4 mr-2" />
                {isZh ? '发布 Agent' : 'Publish Agent'}
              </Button>
            )}
          </div>

          {/* 模式切换按钮 */}
          <div className="p-4 border-b border-white/10">
            <div className="flex space-x-1">
              <Button
                variant={sidebarMode === 'agents' ? 'default' : 'outline'}
                size="sm"
                className={`flex-1 ${sidebarMode === 'agents' ? 'bg-gradient-to-r from-red-500 to-pink-500' : 'bg-white/5 border-white/10 text-gray-400 hover:text-white hover:bg-white/10'}`}
                onClick={() => setSidebarMode('agents')}
              >
                <Brain className="w-4 h-4" />
                <span className="ml-1">{isZh ? 'AI代理' : 'AI'}</span>
              </Button>
              <Button
                variant={sidebarMode === 'workflows' ? 'default' : 'outline'}
                size="sm"
                className={`flex-1 ${sidebarMode === 'workflows' ? 'bg-gradient-to-r from-red-500 to-pink-500' : 'bg-white/5 border-white/10 text-gray-400 hover:text-white hover:bg-white/10'}`}
                onClick={() => setSidebarMode('workflows')}
              >
                <GitBranch className="w-4 h-4" />
                <span className="ml-1">{isZh ? '工作流' : 'Flow'}</span>
              </Button>
              <Button
                variant={sidebarMode === 'knowledge' ? 'default' : 'outline'}
                size="sm"
                className={`flex-1 ${sidebarMode === 'knowledge' ? 'bg-gradient-to-r from-red-500 to-pink-500' : 'bg-white/5 border-white/10 text-gray-400 hover:text-white hover:bg-white/10'}`}
                onClick={() => setSidebarMode('knowledge')}
              >
                <Database className="w-4 h-4" />
                <span className="ml-1">{isZh ? '知识库' : 'KB'}</span>
              </Button>
            </div>
          </div>

          {/* 左侧内容区域 */}
          {renderLeftSidebarContent()}

          {/* 项目统计 */}
          <div className="p-4 border-t border-white/10 bg-gradient-to-br from-slate-900/50 to-slate-800/30 shrink-0">
            <div className="grid grid-cols-2 gap-2 text-center">
              <div className="p-2 rounded-xl bg-slate-800/30 border border-white/5">
                <p className="text-lg font-bold text-white">{completedProjects}/{totalProjects}</p>
                <p className="text-xs text-gray-500">{isZh ? '已完成' : 'Completed'}</p>
              </div>
              <div className="p-2 rounded-xl bg-slate-800/30 border border-white/5">
                <p className="text-lg font-bold text-white">{totalViews.toLocaleString()}</p>
                <p className="text-xs text-gray-500">{isZh ? '总播放' : 'Total Views'}</p>
              </div>
            </div>
          </div>
        </motion.div>

        {/* 中间聊天区域 - 自适应宽度 */}
        <div className="flex-1 relative group min-h-0 flex flex-col">
          {/* 头部 - 固定高度，包含模式切换 */}
          <div className="h-16 border-b border-white/10 flex items-center justify-between px-6 bg-slate-900/30 backdrop-blur-sm shrink-0">
            <div className="flex items-center gap-3">
              {selectedProject ? (
                <>
                  <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-red-500 to-pink-500 flex items-center justify-center shadow-lg shadow-pink-500/20">
                    <Film className="w-5 h-5 text-white" />
                  </div>
                  <div>
                    <h3 className="font-medium text-white">{selectedProject.name}</h3>
                    <p className="text-xs text-gray-400 flex items-center gap-1">
                      <span className="w-1.5 h-1.5 rounded-full bg-green-400 animate-pulse" />
                      {isZh ? '4个AI助手在线' : '4 AI assistants online'}
                    </p>
                  </div>
                </>
              ) : (
                <span className="text-gray-400">{isZh ? '请选择一个项目' : 'Please select a project'}</span>
              )}
            </div>

            {/* 顶部模式切换按钮 */}
            <div className="flex items-center gap-2">
              <Button
                variant={workspaceMode === 'chat' ? 'default' : 'ghost'}
                size="sm"
                onClick={() => setWorkspaceMode('chat')}
                className={workspaceMode === 'chat' ? 'bg-gradient-to-r from-red-500 to-pink-500' : 'text-white/70 hover:text-white hover:bg-white/10'}
              >
                <Zap className="w-4 h-4 mr-1" />
                {isZh ? '工作台' : 'Workbench'}
              </Button>
              <Button
                variant={workspaceMode === 'coder' ? 'default' : 'ghost'}
                size="sm"
                onClick={() => setWorkspaceMode('coder')}
                className={workspaceMode === 'coder' ? 'bg-gradient-to-r from-red-500 to-pink-500' : 'text-white/70 hover:text-white hover:bg-white/10'}
              >
                <Code className="w-4 h-4 mr-1" />
                CODER
              </Button>
              <Button
                variant={workspaceMode === 'browser' ? 'default' : 'ghost'}
                size="sm"
                onClick={() => setWorkspaceMode('browser')}
                className={workspaceMode === 'browser' ? 'bg-gradient-to-r from-red-500 to-pink-500' : 'text-white/70 hover:text-white hover:bg-white/10'}
              >
                <Globe className="w-4 h-4 mr-1" />
                {isZh ? '浏览器' : 'Browser'}
              </Button>
              <Button
                variant={workspaceMode === 'settings' ? 'default' : 'ghost'}
                size="sm"
                onClick={() => setWorkspaceMode('settings')}
                className={workspaceMode === 'settings' ? 'bg-gradient-to-r from-red-500 to-pink-500' : 'text-white/70 hover:text-white hover:bg-white/10'}
              >
                <Settings className="w-4 h-4 mr-1" />
                {isZh ? '参数' : 'Settings'}
              </Button>
              <Button
                variant={workspaceMode === 'vphone' ? 'default' : 'ghost'}
                size="sm"
                onClick={() => setWorkspaceMode('vphone')}
                className={workspaceMode === 'vphone' ? 'bg-gradient-to-r from-red-500 to-pink-500' : 'text-white/70 hover:text-white hover:bg-white/10'}
              >
                <Smartphone className="w-4 h-4 mr-1" />
                {isZh ? '虚拟手机' : 'VPhone'}
              </Button>
            </div>
          </div>

          {/* 消息列表 - 可滚动 - 仅在chat模式显示 */}
          {workspaceMode === 'chat' && (
          <div className="flex-1 p-6 overflow-y-auto scrollbar-thin scrollbar-thumb-white/10 scrollbar-track-transparent hover:scrollbar-thumb-white/20 min-h-0">
            <div className="space-y-4 max-w-4xl mx-auto">
              <AnimatePresence>
                {messages.map((message) => (
                  <motion.div
                    key={message.id}
                    initial={{ opacity: 0, x: message.role === 'user' ? 20 : -20 }}
                    animate={{ opacity: 1, x: 0 }}
                    exit={{ opacity: 0 }}
                    transition={{ duration: 0.3, ease: "easeOut" }}
                    className={`flex gap-3 ${message.role === 'user' ? 'flex-row-reverse' : ''}`}
                  >
                    <Avatar className={`w-10 h-10 ${message.role === 'assistant' ? 'ring-2 ring-pink-500/50 shadow-lg shadow-pink-500/20' : ''}`}>
                      {message.role === 'assistant' ? (
                        <AvatarFallback className="bg-gradient-to-br from-red-500 to-pink-500 text-white text-lg">
                          {message.agentAvatar}
                        </AvatarFallback>
                      ) : (
                        <AvatarFallback className="bg-slate-700">
                          <User className="w-4 h-4 text-gray-300" />
                        </AvatarFallback>
                      )}
                    </Avatar>
                    <div className={`max-w-[80%] ${message.role === 'user' ? 'text-right' : ''}`}>
                      {message.role === 'assistant' && (
                        <div className="flex items-center gap-2 mb-1">
                          <span className="text-xs font-medium text-pink-400">{message.agentName}</span>
                          <Badge variant="secondary" className="text-xs bg-pink-500/20 text-pink-300 border-0">
                            AI
                          </Badge>
                        </div>
                      )}
                      <motion.div
                        initial={{ scale: 0.95 }}
                        animate={{ scale: 1 }}
                        transition={{ duration: 0.2 }}
                        className={`p-3 rounded-2xl text-sm leading-relaxed ${
                          message.role === 'user'
                            ? 'bg-gradient-to-r from-red-500 via-pink-500 to-rose-500 text-white shadow-lg shadow-pink-500/20'
                            : 'bg-slate-800/80 backdrop-blur-sm border border-white/10'
                        }`}
                      >
                        <div className="whitespace-pre-wrap text-gray-100">{message.content}</div>
                      </motion.div>
                      <span className="text-xs text-gray-500 mt-1 inline-block">
                        {formatTime(message.timestamp)}
                      </span>
                    </div>
                  </motion.div>
                ))}
              </AnimatePresence>
              {isTyping && (
                <motion.div
                  initial={{ opacity: 0, y: 10 }}
                  animate={{ opacity: 1, y: 0 }}
                  className="flex gap-3"
                >
                  <Avatar className="w-10 h-10 ring-2 ring-pink-500/50 shadow-lg shadow-pink-500/20">
                    <AvatarFallback className="bg-gradient-to-br from-red-500 to-pink-500 text-white text-lg">
                      🎬
                    </AvatarFallback>
                  </Avatar>
                  <div className="bg-slate-800/80 backdrop-blur-sm border border-white/10 p-3 rounded-2xl">
                    <div className="flex gap-1">
                      <span className="w-2 h-2 bg-pink-400 rounded-full animate-bounce shadow-[0_0_8px_rgba(244,114,182,0.6)]" style={{ animationDelay: '0ms' }} />
                      <span className="w-2 h-2 bg-pink-400 rounded-full animate-bounce shadow-[0_0_8px_rgba(244,114,182,0.6)]" style={{ animationDelay: '150ms' }} />
                      <span className="w-2 h-2 bg-pink-400 rounded-full animate-bounce shadow-[0_0_8px_rgba(244,114,182,0.6)]" style={{ animationDelay: '300ms' }} />
                    </div>
                  </div>
                </motion.div>
              )}
              <div ref={messagesEndRef} />
            </div>
          </div>
          )}

          {/* CODER模式 */}
          {workspaceMode === 'coder' && (
          <div className="flex-1 p-6 min-h-0 overflow-hidden">
            <div className="h-full max-w-4xl mx-auto">
              <div className="h-full p-6 rounded-xl bg-slate-900/50 border border-white/10 flex flex-col">
                <div className="flex items-center gap-2 mb-4 shrink-0">
                  <Code className="w-5 h-5 text-pink-400" />
                  <h3 className="text-lg font-medium text-white">{isZh ? '代码编辑器' : 'Code Editor'}</h3>
                </div>
                <div className="flex-1 p-4 rounded-lg bg-slate-950 border border-white/10 font-mono text-sm text-gray-300 space-y-2 overflow-y-auto">
                  <div className="text-gray-500">// {isZh ? '视频自动化脚本' : 'Video Automation Script'}</div>
                  <div><span className="text-pink-400">const</span> <span className="text-blue-400">videoConfig</span> = {'{'}</div>
                  <div className="pl-4"><span className="text-green-400">title</span>: <span className="text-yellow-400">'{selectedProject?.name || 'Product Video'}'</span>,</div>
                  <div className="pl-4"><span className="text-green-400">duration</span>: {selectedProject?.duration || 60},</div>
                  <div className="pl-4"><span className="text-green-400">resolution</span>: <span className="text-yellow-400">'1920x1080'</span>,</div>
                  <div className="pl-4"><span className="text-green-400">fps</span>: <span className="text-orange-400">30</span></div>
                  <div>{'}'};</div>
                  <div className="mt-4 text-gray-500">// {isZh ? '渲染配置' : 'Render Configuration'}</div>
                  <div><span className="text-pink-400">async function</span> <span className="text-blue-400">renderVideo</span>() {'{'}</div>
                  <div className="pl-4"><span className="text-pink-400">const</span> frames = <span className="text-pink-400">await</span> generateFrames(videoConfig);</div>
                  <div className="pl-4"><span className="text-pink-400">return</span> compileVideo(frames);</div>
                  <div>{'}'}</div>
                </div>
              </div>
            </div>
          </div>
          )}

          {/* BROWSER模式 */}
          {workspaceMode === 'browser' && (
          <div className="flex-1 p-6 min-h-0 overflow-hidden">
            <div className="h-full max-w-4xl mx-auto">
              <div className="h-full p-6 rounded-xl bg-slate-900/50 border border-white/10 flex flex-col">
                <div className="flex items-center gap-2 mb-4 shrink-0">
                  <Globe className="w-5 h-5 text-pink-400" />
                  <h3 className="text-lg font-medium text-white">{isZh ? '浏览器预览' : 'Browser Preview'}</h3>
                </div>
                <div className="flex-1 p-4 rounded-lg bg-white border border-white/10 overflow-y-auto">
                  <div className="border-b pb-2 mb-4 flex items-center gap-2">
                    <div className="flex gap-1.5">
                      <div className="w-3 h-3 rounded-full bg-red-400" />
                      <div className="w-3 h-3 rounded-full bg-yellow-400" />
                      <div className="w-3 h-3 rounded-full bg-green-400" />
                    </div>
                    <div className="flex-1 bg-gray-100 rounded px-3 py-1 text-sm text-gray-600">
                      https://gaas-platform.com/video/preview/{selectedProject?.id || 'video-1'}
                    </div>
                  </div>
                  <div className="space-y-4 text-gray-800">
                    <div className="p-4 bg-gradient-to-r from-red-100 to-pink-100 rounded-lg text-center">
                      <div className="w-full h-40 bg-gradient-to-br from-red-400 to-pink-500 rounded-lg flex items-center justify-center mb-3">
                        <Film className="w-12 h-12 text-white" />
                      </div>
                      <h4 className="font-bold text-lg text-pink-800">{selectedProject?.name || (isZh ? '产品介绍视频' : 'Product Video')}</h4>
                      <p className="text-sm text-gray-600 mt-1">{selectedProject?.description || (isZh ? 'AI生成的产品宣传视频' : 'AI-generated promotional video')}</p>
                      <div className="flex justify-center gap-4 mt-3">
                        <span className="text-sm text-gray-500"><Eye className="w-4 h-4 inline mr-1" />{(selectedProject?.views || 0).toLocaleString()}</span>
                        <span className="text-sm text-gray-500"><Heart className="w-4 h-4 inline mr-1" />{(selectedProject?.likes || 0).toLocaleString()}</span>
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>
          )}

          {/* SETTINGS模式 */}
          {workspaceMode === 'settings' && (
          <div className="flex-1 p-6 min-h-0 overflow-hidden">
            <div className="h-full max-w-4xl mx-auto">
              <div className="h-full p-6 rounded-xl bg-slate-900/50 border border-white/10 flex flex-col">
                <div className="flex items-center gap-2 mb-4 shrink-0">
                  <Settings className="w-5 h-5 text-pink-400" />
                  <h3 className="text-lg font-medium text-white">{isZh ? '视频参数设置' : 'Video Settings'}</h3>
                </div>
                <div className="flex-1 space-y-4 overflow-y-auto">
                  <div className="flex items-center justify-between p-3 rounded-lg bg-white/5">
                    <div>
                      <div className="text-white font-medium">{isZh ? '4K分辨率' : '4K Resolution'}</div>
                      <div className="text-sm text-gray-500">{isZh ? '启用3840x2160输出' : 'Enable 3840x2160 output'}</div>
                    </div>
                    <input type="checkbox" className="w-5 h-5 rounded accent-pink-500" />
                  </div>
                  <div className="flex items-center justify-between p-3 rounded-lg bg-white/5">
                    <div>
                      <div className="text-white font-medium">{isZh ? '60FPS' : '60FPS'}</div>
                      <div className="text-sm text-gray-500">{isZh ? '启用60帧每秒' : 'Enable 60 frames per second'}</div>
                    </div>
                    <input type="checkbox" className="w-5 h-5 rounded accent-pink-500" defaultChecked />
                  </div>
                  <div className="flex items-center justify-between p-3 rounded-lg bg-white/5">
                    <div>
                      <div className="text-white font-medium">{isZh ? 'AI自动剪辑' : 'AI Auto Edit'}</div>
                      <div className="text-sm text-gray-500">{isZh ? '智能识别关键片段' : 'Intelligently identify key clips'}</div>
                    </div>
                    <input type="checkbox" className="w-5 h-5 rounded accent-pink-500" defaultChecked />
                  </div>
                  <div className="p-3 rounded-lg bg-white/5">
                    <div className="text-white font-medium mb-2">{isZh ? '输出质量' : 'Output Quality'}</div>
                    <div className="flex items-center gap-4">
                      <input type="range" className="flex-1" min="1" max="100" defaultValue={85} />
                      <span className="text-white w-12 text-right">85%</span>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>
          )}

          {/* VPHONE模式 */}
          {workspaceMode === 'vphone' && (
          <div className="flex-1 p-6 min-h-0 overflow-hidden">
            <div className="h-full max-w-4xl mx-auto">
              <VPhoneControlCard
                workbenchType="video"
                projectId={selectedProject?.id || 'default'}
                isZh={isZh}
              />
            </div>
          </div>
          )}

          {/* 输入框 - 固定在底部 - 仅在chat模式显示 */}
          {workspaceMode === 'chat' && (
          <div className="p-4 border-t border-white/10 bg-slate-900/30 backdrop-blur-sm shrink-0">
            <div className="max-w-4xl mx-auto">
              <div className="flex gap-2 items-end">
                <div className="flex-1 relative">
                  <div className="relative bg-slate-800/50 border border-white/10 rounded-2xl focus-within:border-pink-500/50 focus-within:bg-slate-800/80 transition-all duration-300">
                    <Input
                      value={inputMessage}
                      onChange={(e) => setInputMessage(e.target.value)}
                      onKeyDown={(e) => e.key === 'Enter' && !e.shiftKey && handleSendMessage()}
                      placeholder={isZh ? '描述您想制作的视频...例如"帮我生成一个产品介绍视频"' : 'Describe the video you want to create...'}
                      className="pr-20 py-4 min-h-[52px] bg-transparent border-0 focus-visible:ring-0 focus-visible:ring-offset-0 text-gray-100 placeholder:text-gray-500"
                    />
                    <div className="absolute right-2 top-1/2 -translate-y-1/2 flex gap-1">
                      <Button variant="ghost" size="icon" className="h-8 w-8 text-gray-400 hover:text-white hover:bg-white/10">
                        <Paperclip className="w-4 h-4" />
                      </Button>
                      <Button variant="ghost" size="icon" className="h-8 w-8 text-gray-400 hover:text-white hover:bg-white/10">
                        <Mic className="w-4 h-4" />
                      </Button>
                    </div>
                  </div>
                </div>
                <Button
                  onClick={handleSendMessage}
                  disabled={!inputMessage.trim() || isTyping}
                  className="h-[52px] px-4 bg-gradient-to-r from-red-500 via-pink-500 to-rose-500 hover:opacity-90 text-white shadow-lg shadow-pink-500/20 transition-all duration-300 hover:shadow-xl hover:shadow-pink-500/30 rounded-xl disabled:opacity-50"
                >
                  <Send className="w-5 h-5" />
                </Button>
              </div>
              <p className="text-xs text-center text-gray-500 mt-2">
                {isZh ? 'AI助手可以帮您生成脚本、剪辑视频、配音和添加特效' : 'AI assistants can help generate scripts, edit videos, voiceover, and add effects'}
              </p>
            </div>
          </div>
          )}
        </div>

        {/* 右侧边栏 - 固定宽度 320px (w-80) */}
        <motion.div
          initial={{ opacity: 0, x: 20 }}
          animate={{ opacity: 1, x: 0 }}
          transition={{ duration: 0.5 }}
          className="w-80 bg-slate-900/50 border-l border-white/10 flex flex-col backdrop-blur-xl"
        >
          {/* 右侧切换按钮 */}
          <div className="p-4 border-b border-white/10">
            <div className="flex space-x-1">
              <Button
                variant={rightSidebarMode === 'team' ? 'default' : 'outline'}
                size="sm"
                className={`flex-1 ${rightSidebarMode === 'team' ? 'bg-gradient-to-r from-red-500 to-pink-500' : 'bg-white/5 border-white/10 text-gray-400 hover:text-white hover:bg-white/10'}`}
                onClick={() => setRightSidebarMode('team')}
              >
                <Users className="w-4 h-4" />
                <span className="ml-1">{isZh ? 'AI团队' : 'Team'}</span>
              </Button>
              <Button
                variant={rightSidebarMode === 'resources' ? 'default' : 'outline'}
                size="sm"
                className={`flex-1 ${rightSidebarMode === 'resources' ? 'bg-gradient-to-r from-red-500 to-pink-500' : 'bg-white/5 border-white/10 text-gray-400 hover:text-white hover:bg-white/10'}`}
                onClick={() => setRightSidebarMode('resources')}
              >
                <Library className="w-4 h-4" />
                <span className="ml-1">{isZh ? '素材库' : 'Library'}</span>
              </Button>
              <Button
                variant={rightSidebarMode === 'data' ? 'default' : 'outline'}
                size="sm"
                className={`flex-1 ${rightSidebarMode === 'data' ? 'bg-gradient-to-r from-red-500 to-pink-500' : 'bg-white/5 border-white/10 text-gray-400 hover:text-white hover:bg-white/10'}`}
                onClick={() => setRightSidebarMode('data')}
              >
                <PieChart className="w-4 h-4" />
                <span className="ml-1">{isZh ? '状态' : 'Status'}</span>
              </Button>
            </div>
          </div>

          {/* 右侧内容区域 */}
          {renderRightSidebarContent()}

          {/* AI工具快捷操作 */}
          <div className="p-4 border-t border-white/10 bg-gradient-to-br from-slate-900/50 to-slate-800/30 shrink-0">
            <h3 className="font-semibold mb-3 flex items-center gap-2 text-white">
              <Wand2 className="w-4 h-4 text-pink-400" />
              {isZh ? 'AI工具' : 'AI Tools'}
            </h3>
            <div className="grid grid-cols-2 gap-2">
              <Button variant="outline" className="h-auto py-3 flex flex-col items-center gap-1 border-white/10 bg-slate-800/30 hover:bg-slate-800/50 hover:border-pink-500/30 text-gray-300 hover:text-white transition-all duration-300">
                <FileVideo className="w-5 h-5 text-pink-400" />
                <span className="text-xs">{isZh ? '生成视频' : 'Gen Video'}</span>
              </Button>
              <Button variant="outline" className="h-auto py-3 flex flex-col items-center gap-1 border-white/10 bg-slate-800/30 hover:bg-slate-800/50 hover:border-pink-500/30 text-gray-300 hover:text-white transition-all duration-300">
                <Type className="w-5 h-5 text-pink-400" />
                <span className="text-xs">{isZh ? '生成脚本' : 'Gen Script'}</span>
              </Button>
              <Button variant="outline" className="h-auto py-3 flex flex-col items-center gap-1 border-white/10 bg-slate-800/30 hover:bg-slate-800/50 hover:border-pink-500/30 text-gray-300 hover:text-white transition-all duration-300">
                <Volume2 className="w-5 h-5 text-pink-400" />
                <span className="text-xs">{isZh ? 'AI配音' : 'AI Voice'}</span>
              </Button>
              <Button variant="outline" className="h-auto py-3 flex flex-col items-center gap-1 border-white/10 bg-slate-800/30 hover:bg-slate-800/50 hover:border-pink-500/30 text-gray-300 hover:text-white transition-all duration-300">
                <Palette className="w-5 h-5 text-pink-400" />
                <span className="text-xs">{isZh ? 'AI特效' : 'AI Effects'}</span>
              </Button>
            </div>
          </div>
        </motion.div>
      </div>

      {/* 创建项目对话框 */}
      <Dialog open={createDialogOpen} onOpenChange={setCreateDialogOpen}>
        <DialogContent className="bg-slate-900 border-white/10">
          <DialogHeader>
            <DialogTitle className="text-white">{isZh ? '新建视频项目' : 'New Video Project'}</DialogTitle>
            <DialogDescription className="text-gray-400">
              {isZh ? '创建一个新的视频制作项目' : 'Create a new video production project'}
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-4 py-4">
            <div className="space-y-2">
              <label className="text-sm font-medium text-white">{isZh ? '项目名称' : 'Project Name'}</label>
              <Input
                value={newProjectName}
                onChange={(e) => setNewProjectName(e.target.value)}
                placeholder={isZh ? '例如：产品宣传视频' : 'e.g., Product Promo Video'}
                className="bg-slate-800/50 border-white/10 focus:border-pink-500/50 text-white placeholder:text-gray-500"
              />
            </div>
            <div className="space-y-2">
              <label className="text-sm font-medium text-white">{isZh ? '描述' : 'Description'}</label>
              <Input
                value={newProjectDesc}
                onChange={(e) => setNewProjectDesc(e.target.value)}
                placeholder={isZh ? '描述您的视频内容...' : 'Describe your video content...'}
                className="bg-slate-800/50 border-white/10 focus:border-pink-500/50 text-white placeholder:text-gray-500"
              />
            </div>
          </div>
          <div className="flex justify-end gap-2">
            <Button variant="outline" onClick={() => setCreateDialogOpen(false)} className="border-white/10 text-gray-300 hover:bg-white/10 hover:text-white">
              {isZh ? '取消' : 'Cancel'}
            </Button>
            <Button onClick={handleCreateProject} className="bg-gradient-to-r from-red-500 via-pink-500 to-rose-500 hover:opacity-90 text-white shadow-lg shadow-pink-500/20">
              <Plus className="w-4 h-4 mr-2" />
              {isZh ? '创建' : 'Create'}
            </Button>
          </div>
        </DialogContent>
      </Dialog>
      {/* 发布Agent对话框 */}
      {selectedProject && (
        <PublishAgentDialog
          isOpen={publishDialogOpen}
          onClose={() => setPublishDialogOpen(false)}
          workbenchType="video"
          sourceAgentId={selectedProject.id}
          sourceAgentName={selectedProject.name}
        />
      )}
    </div>
  );
}
