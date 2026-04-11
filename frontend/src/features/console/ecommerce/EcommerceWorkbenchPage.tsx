/**
 * 电商工作台 - 增强版
 * 整合AI工作台和完整电商功能
 */

import { useState, useRef, useEffect } from 'react';
import { useToast } from '@/hooks/use-toast';
import { useLanguage } from '@/context/LanguageContext';
import {
  ShoppingBag,
  Store,
  Package,
  Bot,
  Plus,
  Send,
  Paperclip,
  Mic,
  MoreVertical,
  Trash2,
  Settings,
  User,
  Sparkles,
  Search,
  Clock,
  DollarSign,
  TrendingUp,
  TrendingDown,
  ShoppingCart,
  Users,
  Target,
  Megaphone,
  Tag,
  Star,
  Truck,
  MessageSquare,
  BarChart3,
  Gift,
  Zap,
  CheckCircle2,
  AlertCircle,
  Image,
  PenTool,
  Headphones,
  Percent,
  Heart,
  Code,
  Globe,
  Brain,
  Database,
  GitBranch,
  FolderOpen,
  Terminal,
  Library,
  BookOpen,
  Workflow,
  Lightbulb,
  FileText,
  PieChart,
  Minus,
  Check,
  Loader2,
  Edit,
  Play,
  UploadCloud,
  LayoutGrid,
  ArrowRight,
  Smartphone,
} from 'lucide-react';
import { VPhoneControlCard } from '../vphone/components/VPhoneControlCard';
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
import { Switch } from '@/components/ui/switch';
import { motion, AnimatePresence } from 'framer-motion';
import { PublishAgentDialog } from '../agent-market/components/PublishAgentDialog';
import { EcommerceWorkbench } from './components/EcommerceWorkbench';

// 状态类型定义
type SidebarMode = 'agents' | 'workflows' | 'knowledge';
type RightSidebarMode = 'team' | 'resources' | 'data';
type WorkspaceMode = 'chat' | 'coder' | 'browser' | 'settings' | 'full' | 'vphone';

// 工作流类型定义
interface Workflow {
  id: string;
  name: string;
  status: 'running' | 'completed' | 'paused' | 'failed';
  executions: number;
  lastRun: string;
  description: string;
}

// 知识库文件类型定义
interface KnowledgeFile {
  id: string;
  name: string;
  size: string;
  uploadTime: string;
  type: string;
  status: 'processing' | 'processed';
}

// 电商项目类型
interface EcommerceProject {
  id: string;
  name: string;
  description?: string;
  status: 'active' | 'paused' | 'archived';
  type: 'store' | 'campaign' | 'secondhand';
  createdAt: string;
  updatedAt: string;
  revenue?: number;
  orders?: number;
  products?: number;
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
  type: 'product' | 'order' | 'data' | 'image';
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

// 商品数据
interface Product {
  id: string;
  name: string;
  price: number;
  stock: number;
  sales: number;
  rating: number;
  status: 'active' | 'out_of_stock' | 'draft';
}

// 订单数据
interface Order {
  id: string;
  customer: string;
  amount: number;
  status: 'pending' | 'shipped' | 'delivered' | 'cancelled';
  date: string;
}

export default function EcommerceWorkbenchPage() {
  const { isZh } = useLanguage();
  const { toast } = useToast();
  const messagesEndRef = useRef<HTMLDivElement>(null);

  // 侧边栏模式状态
  const [sidebarMode, setSidebarMode] = useState<SidebarMode>('agents');
  const [rightSidebarMode, setRightSidebarMode] = useState<RightSidebarMode>('team');
  const [workspaceMode, setWorkspaceMode] = useState<WorkspaceMode>('chat');

  // 项目状态
  const [projects, setProjects] = useState<EcommerceProject[]>([
    {
      id: '1',
      name: isZh ? 'AI工具旗舰店' : 'AI Tools Flagship',
      description: isZh ? '主营AI开发工具和服务' : 'Main AI development tools and services',
      status: 'active',
      type: 'store',
      createdAt: '2026-03-20',
      updatedAt: '2026-03-22',
      revenue: 45800,
      orders: 156,
      products: 23
    },
    {
      id: '2',
      name: isZh ? '春季促销' : 'Spring Sale',
      description: isZh ? '2026年春季大促销活动' : '2026 Spring Big Sale Campaign',
      status: 'active',
      type: 'campaign',
      createdAt: '2026-03-18',
      updatedAt: '2026-03-21',
      revenue: 12500,
      orders: 89,
      products: 15
    },
    {
      id: '3',
      name: isZh ? '二手设备市场' : 'Second-hand Devices',
      description: isZh ? '企业级二手设备交易平台' : 'Enterprise second-hand equipment marketplace',
      status: 'active',
      type: 'secondhand',
      createdAt: '2026-03-15',
      updatedAt: '2026-03-20',
      revenue: 8200,
      orders: 45,
      products: 67
    }
  ]);

  const [selectedProject, setSelectedProject] = useState<EcommerceProject | null>(projects[0]);
  const [messages, setMessages] = useState<Message[]>([
    {
      id: '1',
      role: 'assistant',
      content: isZh
        ? '你好！我是你的AI电商运营团队。我可以帮你：\n1. 🏪 店铺运营和商品管理\n2. 📢 智能营销和活动策划\n3. 💬 客服对话和订单处理\n4. 📊 数据分析和选品建议\n\n请告诉我今天想做什么？'
        : 'Hello! I am your AI e-commerce team. I can help you:\n1. 🏪 Store operations and product management\n2. 📢 Smart marketing and campaign planning\n3. 💬 Customer service and order processing\n4. 📊 Data analysis and product selection\n\nWhat would you like to do today?',
      timestamp: new Date().toISOString(),
      agentName: isZh ? '店铺运营' : 'Store Manager',
      agentAvatar: '🏪'
    }
  ]);
  const [inputMessage, setInputMessage] = useState('');
  const [isTyping, setIsTyping] = useState(false);
  const [createDialogOpen, setCreateDialogOpen] = useState(false);
  const [newProjectName, setNewProjectName] = useState('');
  const [newProjectDesc, setNewProjectDesc] = useState('');
  const [aiMarketingEnabled, setAiMarketingEnabled] = useState(true);

  // 发布Agent对话框状态
  const [publishDialogOpen, setPublishDialogOpen] = useState(false);

  // 工作流状态
  const [workflows, setWorkflows] = useState<Workflow[]>([
    {
      id: '1',
      name: isZh ? '自动上架流程' : 'Auto Listing Workflow',
      status: 'running',
      executions: 12,
      lastRun: isZh ? '5分钟前' : '5m ago',
      description: isZh ? '自动优化标题并批量上架商品' : 'Auto-optimize titles and batch list products',
    },
    {
      id: '2',
      name: isZh ? '智能客服流程' : 'Smart CS Workflow',
      status: 'completed',
      executions: 8,
      lastRun: isZh ? '1小时前' : '1h ago',
      description: isZh ? '自动回复常见问题和处理退款' : 'Auto-reply common questions and handle refunds',
    },
    {
      id: '3',
      name: isZh ? '库存同步流程' : 'Inventory Sync Workflow',
      status: 'paused',
      executions: 3,
      lastRun: isZh ? '2小时前' : '2h ago',
      description: isZh ? '多平台库存自动同步' : 'Multi-platform inventory sync',
    },
  ]);

  // 知识库文件状态
  const [knowledgeFiles, setKnowledgeFiles] = useState<KnowledgeFile[]>([
    {
      id: '1',
      name: isZh ? '商品文案模板.pdf' : 'Product Copy Templates.pdf',
      size: '2.3MB',
      uploadTime: isZh ? '1天前' : '1d ago',
      type: 'pdf',
      status: 'processed',
    },
    {
      id: '2',
      name: isZh ? '营销活动手册.docx' : 'Marketing Playbook.docx',
      size: '1.8MB',
      uploadTime: isZh ? '2天前' : '2d ago',
      type: 'docx',
      status: 'processed',
    },
    {
      id: '3',
      name: isZh ? '客户画像数据.txt' : 'Customer Personas.txt',
      size: '456KB',
      uploadTime: isZh ? '3天前' : '3d ago',
      type: 'txt',
      status: 'processed',
    },
  ]);

  // 文件输入引用
  const fileInputRef = useRef<HTMLInputElement>(null);

  // AI Agents
  const agents: AIAgent[] = [
    {
      id: '1',
      name: isZh ? '店铺运营' : 'Store Manager',
      role: isZh ? '店铺管理' : 'Store Mgmt',
      description: isZh ? '店铺运营和商品上架' : 'Store operations and product listing',
      avatar: '🏪',
      color: 'from-orange-500 to-amber-500',
      status: 'online',
      capabilities: [isZh ? '商品上架' : 'Listing', isZh ? '库存管理' : 'Inventory', isZh ? '价格优化' : 'Pricing']
    },
    {
      id: '2',
      name: isZh ? '商品专家' : 'Product Expert',
      role: isZh ? '商品优化' : 'Product Opt',
      description: isZh ? '商品标题、描述和SEO优化' : 'Product title, description and SEO optimization',
      avatar: '📦',
      color: 'from-amber-500 to-yellow-500',
      status: 'online',
      capabilities: [isZh ? '标题优化' : 'Title SEO', isZh ? '描述生成' : 'Description', isZh ? '图片建议' : 'Images']
    },
    {
      id: '3',
      name: isZh ? '活动策划' : 'Campaign Planner',
      role: isZh ? '营销活动' : 'Marketing',
      description: isZh ? '促销活动和营销策略' : 'Promotions and marketing strategies',
      avatar: '🎯',
      color: 'from-orange-600 to-amber-600',
      status: 'online',
      capabilities: [isZh ? '活动策划' : 'Campaign', isZh ? '优惠券' : 'Coupons', isZh ? '秒杀' : 'Flash Sale']
    },
    {
      id: '4',
      name: isZh ? '智能客服' : 'AI Support',
      role: isZh ? '客户服务' : 'Customer Svc',
      description: isZh ? '自动回复和订单处理' : 'Auto-reply and order processing',
      avatar: '💬',
      color: 'from-yellow-500 to-orange-500',
      status: 'online',
      capabilities: [isZh ? '自动回复' : 'Auto Reply', isZh ? '订单查询' : 'Orders', isZh ? '退换货' : 'Returns']
    }
  ];

  // 商品数据
  const products: Product[] = [
    { id: '1', name: isZh ? 'AI开发工具包 Pro' : 'AI Dev Toolkit Pro', price: 299, stock: 156, sales: 89, rating: 4.8, status: 'active' },
    { id: '2', name: isZh ? '智能数据分析服务' : 'Smart Data Analysis', price: 99, stock: 999, sales: 234, rating: 4.9, status: 'active' },
    { id: '3', name: isZh ? 'API调用额度包' : 'API Credits Pack', price: 49, stock: 45, sales: 567, rating: 4.7, status: 'active' },
    { id: '4', name: isZh ? '企业级GPU租赁' : 'Enterprise GPU Rental', price: 599, stock: 12, sales: 23, rating: 4.6, status: 'out_of_stock' }
  ];

  // 订单数据
  const orders: Order[] = [
    { id: 'ORD-001', customer: isZh ? '张三' : 'John D.', amount: 299, status: 'delivered', date: '2026-03-22' },
    { id: 'ORD-002', customer: isZh ? '李四' : 'Jane S.', amount: 348, status: 'shipped', date: '2026-03-22' },
    { id: 'ORD-003', customer: isZh ? '王五' : 'Mike T.', amount: 99, status: 'pending', date: '2026-03-21' },
    { id: 'ORD-004', customer: isZh ? '赵六' : 'Sarah L.', amount: 647, status: 'delivered', date: '2026-03-20' }
  ];

  // 处理工作流
  const handleCreateWorkflow = () => {
    const newWorkflow: Workflow = {
      id: Date.now().toString(),
      name: isZh ? '新工作流' : 'New Workflow',
      status: 'paused',
      executions: 0,
      lastRun: isZh ? '从未' : 'Never',
      description: isZh ? '新建的工作流' : 'Newly created workflow',
    };
    setWorkflows([...workflows, newWorkflow]);
    toast({ title: isZh ? '工作流创建成功' : 'Workflow created' });
  };

  const handleEditWorkflow = (workflowId: string) => {
    toast({ title: isZh ? '编辑工作流' : 'Edit workflow', description: workflowId });
  };

  const handleToggleWorkflow = (workflowId: string) => {
    setWorkflows(
      workflows.map((w) => {
        if (w.id === workflowId) {
          return { ...w, status: w.status === 'running' ? 'paused' : 'running' };
        }
        return w;
      })
    );
  };

  const handleDeleteWorkflow = (workflowId: string) => {
    if (confirm(isZh ? '确定要删除此工作流吗？' : 'Are you sure?')) {
      setWorkflows(workflows.filter((w) => w.id !== workflowId));
      toast({ title: isZh ? '工作流已删除' : 'Workflow deleted' });
    }
  };

  // 处理知识库
  const handleFileUpload = () => {
    fileInputRef.current?.click();
  };

  const handleFileSelect = (e: React.ChangeEvent<HTMLInputElement>) => {
    const files = e.target.files;
    if (files) {
      Array.from(files).forEach((file) => {
        const newFile: KnowledgeFile = {
          id: Date.now().toString(),
          name: file.name,
          size: `${(file.size / 1024 / 1024).toFixed(1)}MB`,
          uploadTime: isZh ? '刚刚' : 'Just now',
          type: file.name.split('.').pop() || 'unknown',
          status: 'processing',
        };
        setKnowledgeFiles((prev) => [newFile, ...prev]);
        setTimeout(() => {
          setKnowledgeFiles((prev) =>
            prev.map((f) => (f.id === newFile.id ? { ...f, status: 'processed' } : f))
          );
        }, 2000);
      });
      toast({ title: isZh ? '文件上传成功' : 'File uploaded' });
    }
  };

  const handlePreviewFile = (file: KnowledgeFile) => {
    toast({ title: isZh ? '预览文件' : 'Preview file', description: file.name });
  };

  const handleDeleteFile = (fileId: string) => {
    if (confirm(isZh ? '确定要删除此文件吗？' : 'Are you sure?')) {
      setKnowledgeFiles(knowledgeFiles.filter((f) => f.id !== fileId));
      toast({ title: isZh ? '文件已删除' : 'File deleted' });
    }
  };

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

      if (lowerInput.includes('title') || lowerInput.includes('标题') || lowerInput.includes('optimize') || lowerInput.includes('优化')) {
        response = isZh
          ? '我来帮您优化商品标题！\n\n**原标题**：AI开发工具包\n\n**优化建议**：\n✅ **主标题**：【企业级】AI智能开发工具包Pro - Python代码自动生成\n✅ **关键词覆盖**：AI开发、代码生成、Python工具、企业软件\n✅ **卖点提炼**：自动生成、提升效率10倍、企业级安全\n\n预计搜索排名提升：35%\n点击率提升：+22%\n\n需要我为其他商品生成优化标题吗？'
          : 'Let me help optimize your product title!\n\n**Original**: AI Dev Toolkit\n\n**Optimized**: [Enterprise] AI Smart Dev Toolkit Pro - Python Code Auto-Gen\n\n**Keywords**: AI development, code generation, Python tools\n**Selling Points**: Auto-generation, 10x efficiency, enterprise security\n\nExpected search ranking: +35%\nCTR improvement: +22%\n\nShall I optimize titles for other products?';
      } else if (lowerInput.includes('campaign') || lowerInput.includes('活动') || lowerInput.includes('促销')) {
        response = isZh
          ? '🎯 **营销活动策划方案**\n\n**活动名称**：春季AI狂欢节\n**活动时间**：3月25日 - 4月5日\n\n**促销策略**：\n1. 🎁 满299减50，满599减150\n2. ⚡ 每日10:00限时秒杀（5折）\n3. 💝 买一送一（指定工具包）\n4. 🎟️ 新用户专享券（满100减30）\n\n**预期效果**：\n• 订单量增长：+150%\n• GMV增长：+120%\n• 新客获取：+500人\n\n您想要我立即创建这个活动吗？'
          : '🎯 **Campaign Plan**\n\n**Name**: Spring AI Festival\n**Duration**: Mar 25 - Apr 5\n\n**Promotions**:\n1. 🎁 $50 off $299, $150 off $599\n2. ⚡ Daily flash sale at 10AM (50% off)\n3. 💝 Buy 1 Get 1 (selected toolkits)\n4. 🎟️ New user coupon ($30 off $100)\n\n**Expected Results**:\n• Orders: +150%\n• GMV: +120%\n• New customers: +500\n\nShall I create this campaign now?';
      } else if (lowerInput.includes('customer') || lowerInput.includes('客服') || lowerInput.includes('order') || lowerInput.includes('订单')) {
        response = isZh
          ? '💬 **客服智能回复配置**\n\n**高频问题自动回复**：\n\nQ: "什么时候发货？"\nA: "亲，付款后24小时内发货哦~目前您的订单正在加紧处理中！"\n\nQ: "支持退款吗？"\nA: "支持7天无理由退款，虚拟商品未使用可全额退，已使用按比例退~"\n\nQ: "有发票吗？"\nA: "支持开具增值税普通发票/专用发票，下单后联系客服开具哦~"\n\n**当前待处理订单**：12个\n**平均响应时间**：2.3秒\n**客户满意度**：98.5%\n\n需要我帮您处理待回复的消息吗？'
          : '💬 **Smart Reply Configuration**\n\n**Auto-replies for common questions**:\n\nQ: "When will it ship?"\nA: "Within 24 hours of payment! Your order is being processed."\n\nQ: "Refund policy?"\nA: "7-day no-reason return. Digital products: full refund if unused."\n\nQ: "Invoice available?"\nA: "Yes, VAT invoice available. Contact support after ordering."\n\n**Pending orders**: 12\n**Avg response time**: 2.3s\n**CSAT**: 98.5%\n\nShall I help process pending messages?';
      } else if (lowerInput.includes('analytics') || lowerInput.includes('数据') || lowerInput.includes('报表')) {
        response = isZh
          ? '📊 **店铺数据概览**\n\n**今日数据**：\n• 销售额：¥12,580 (+15.3%)\n• 订单数：86 (+8.7%)\n• 访客数：1,234 (+12.1%)\n• 转化率：12.5% (-2.1%)\n\n**本周趋势**：\n• 销售额持续增长，周三达到峰值\n• 新客占比提升，复购率稳定\n• AI工具类目表现最佳\n\n**建议**：\n1. 增加AI工具类商品库存\n2. 优化移动端购物体验\n3. 针对高价值客户推出VIP服务\n\n需要查看详细报表吗？'
          : '📊 **Store Analytics Overview**\n\n**Today**:\n• Sales: $12,580 (+15.3%)\n• Orders: 86 (+8.7%)\n• Visitors: 1,234 (+12.1%)\n• Conversion: 12.5% (-2.1%)\n\n**This Week**:\n• Sales trending upward, peak on Wednesday\n• New customer ratio improved, retention stable\n• AI tools category performing best\n\n**Recommendations**:\n1. Increase AI tools inventory\n2. Optimize mobile shopping experience\n3. Launch VIP service for high-value customers\n\nView detailed reports?';
      } else {
        response = isZh
          ? '好的！我来帮您分析当前店铺情况。\n\n**店铺健康度评分：87/100**\n\n**优势** 📈\n• 商品评分高（平均4.8分）\n• 发货速度快（平均1.2天）\n• 复购率良好（32%）\n\n**待优化** ⚠️\n• 部分商品库存不足（4个SKU）\n• 客服响应时间可优化（目标<1秒）\n• 营销活动频率偏低\n\n**今日建议**：\n1. 补充热销商品库存\n2. 开启春季促销预热\n3. 优化AI工具包标题\n\n您想从哪一项开始？'
          : 'Great! Let me analyze your store performance.\n\n**Store Health Score: 87/100**\n\n**Strengths** 📈\n• High product ratings (avg 4.8)\n• Fast shipping (avg 1.2 days)\n• Good repeat rate (32%)\n\n**To Improve** ⚠️\n• Low stock on some items (4 SKUs)\n• CS response time can improve\n• Campaign frequency could increase\n\n**Today\'s Suggestions**:\n1. Restock popular items\n2. Start Spring Sale preheat\n3. Optimize AI Toolkit title\n\nWhich would you like to start with?';
      }

      const aiMessage: Message = {
        id: (Date.now() + 1).toString(),
        role: 'assistant',
        content: response,
        timestamp: new Date().toISOString(),
        agentName: isZh ? '店铺运营' : 'Store Manager',
        agentAvatar: '🏪'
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

    const newProject: EcommerceProject = {
      id: Date.now().toString(),
      name: newProjectName,
      description: newProjectDesc,
      status: 'active',
      type: 'store',
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString(),
      revenue: 0,
      orders: 0,
      products: 0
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

  const totalRevenue = projects.reduce((sum, p) => sum + (p.revenue || 0), 0);
  const totalOrders = projects.reduce((sum, p) => sum + (p.orders || 0), 0);

  // 左侧边栏内容渲染 - 参考 WorkspaceHomePage 风格
  const renderLeftSidebarContent = () => {
    switch (sidebarMode) {
      case 'agents':
        return (
          <div className="flex-1 p-4 overflow-y-auto scrollbar-thin scrollbar-thumb-white/10 scrollbar-track-transparent hover:scrollbar-thumb-white/20 min-h-0">
            <div className="space-y-3">
              <div className="flex items-center justify-between">
                <h3 className="text-sm font-medium text-white">{isZh ? 'AI代理' : 'AI Agents'}</h3>
                <Button
                  variant="ghost"
                  size="sm"
                  className="h-7 w-7 p-0 hover:bg-green-500/20 hover:text-green-400"
                  title={isZh ? '新建AI代理' : 'New AI Agent'}
                  onClick={() => toast({ title: isZh ? '创建AI代理' : 'Create AI Agent' })}
                >
                  <Plus className="w-4 h-4" />
                </Button>
              </div>
              <div className="space-y-2">
                {agents.map((agent) => (
                  <div key={agent.id} className="group p-3 rounded-lg cursor-pointer hover:bg-white/10 bg-white/5 border border-white/5">
                    <div className="flex items-center space-x-3">
                      <div className={`w-8 h-8 bg-gradient-to-r ${agent.color} rounded-full flex items-center justify-center text-white text-sm font-medium`}>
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
                          onClick={(e) => { e.stopPropagation(); toast({ title: isZh ? '编辑AI代理' : 'Edit AI Agent', description: agent.name }); }}
                        >
                          <Edit className="w-3 h-3" />
                        </Button>
                        <Button
                          variant="ghost"
                          size="sm"
                          className="h-6 w-6 p-0 opacity-0 group-hover:opacity-100 hover:bg-red-500/20 hover:text-red-400 transition-opacity"
                          title={isZh ? '删除AI代理' : 'Delete AI Agent'}
                          onClick={(e) => { e.stopPropagation(); toast({ title: isZh ? '删除AI代理' : 'Delete AI Agent', description: agent.name }); }}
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
          <div className="flex-1 p-4 overflow-y-auto scrollbar-thin scrollbar-thumb-white/10 scrollbar-track-transparent hover:scrollbar-thumb-white/20 min-h-0">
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
          </div>
        );
      case 'knowledge':
        return (
          <div className="flex-1 p-4 overflow-y-auto scrollbar-thin scrollbar-thumb-white/10 scrollbar-track-transparent hover:scrollbar-thumb-white/20 min-h-0">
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
                  className="flex items-center gap-3 p-2 rounded-xl bg-slate-800/30 hover:bg-slate-800/50 transition-all duration-300 cursor-pointer group"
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
              {products.map((product, index) => (
                <motion.div
                  key={product.id}
                  initial={{ opacity: 0, y: 5 }}
                  animate={{ opacity: 1, y: 0 }}
                  transition={{ duration: 0.3, delay: index * 0.05 }}
                  className="p-2 rounded-lg bg-slate-800/20 hover:bg-slate-800/40 transition-all duration-300"
                >
                  <div className="flex items-center justify-between">
                    <span className="text-sm text-white truncate flex-1 group-hover:text-amber-400 transition-colors">{product.name}</span>
                    <span className="text-sm font-medium text-amber-400">${product.price}</span>
                  </div>
                  <div className="flex items-center justify-between mt-1 text-xs text-gray-500">
                    <span className="flex items-center gap-1">
                      <Star className="w-3 h-3 text-amber-400" />
                      {product.rating}
                    </span>
                    <span>{isZh ? '库存' : 'Stock'}: {product.stock}</span>
                    <Badge variant={product.status === 'active' ? 'default' : 'secondary'} className="text-xs bg-amber-500/20 text-amber-300 border-0">
                      {product.status === 'active' ? (isZh ? '在售' : 'Active') : (isZh ? '缺货' : 'OOS')}
                    </Badge>
                  </div>
                </motion.div>
              ))}
            </div>
          </div>
        );
      case 'data':
        return (
          <div className="flex-1 overflow-y-auto scrollbar-thin scrollbar-thumb-white/10 scrollbar-track-transparent hover:scrollbar-thumb-white/20 min-h-0 p-4">
            <div className="space-y-2">
              {orders.map((order, index) => (
                <motion.div
                  key={order.id}
                  initial={{ opacity: 0, y: 5 }}
                  animate={{ opacity: 1, y: 0 }}
                  transition={{ duration: 0.3, delay: index * 0.05 }}
                  className="p-2 rounded-lg bg-slate-800/20 hover:bg-slate-800/40 transition-all duration-300"
                >
                  <div className="flex items-center justify-between">
                    <span className="text-xs font-medium text-white">{order.id}</span>
                    <span className="text-sm font-medium text-amber-400">${order.amount}</span>
                  </div>
                  <div className="flex items-center justify-between mt-1 text-xs text-gray-500">
                    <span>{order.customer}</span>
                    <Badge variant="outline" className="text-xs border-white/10 text-gray-400">
                      {order.status === 'pending' && (isZh ? '待发货' : 'Pending')}
                      {order.status === 'shipped' && (isZh ? '已发货' : 'Shipped')}
                      {order.status === 'delivered' && (isZh ? '已送达' : 'Delivered')}
                    </Badge>
                  </div>
                </motion.div>
              ))}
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
          className="w-80 bg-slate-900/50 flex flex-col backdrop-blur-xl h-full"
        >
          {/* 项目选择器按钮 */}
          <div className="p-4 border-b border-white/10">
            <div className="flex items-center gap-2 mb-4">
              <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-orange-500 to-amber-500 flex items-center justify-center shadow-lg shadow-orange-500/20">
                <ShoppingBag className="w-5 h-5 text-white" />
              </div>
              <h2 className="font-bold text-lg bg-gradient-to-r from-white to-gray-300 bg-clip-text text-transparent">
                {isZh ? '电商工作台' : 'E-commerce Workbench'}
              </h2>
            </div>
            <Button
              onClick={() => setCreateDialogOpen(true)}
              className="w-full bg-gradient-to-r from-orange-500 via-amber-500 to-yellow-500 hover:opacity-90 text-white shadow-lg shadow-orange-500/20 transition-all duration-300 hover:shadow-xl hover:shadow-orange-500/30"
            >
              <Plus className="w-4 h-4 mr-2" />
              {isZh ? '新建项目' : 'New Project'}
            </Button>
            {selectedProject && (
              <Button
                variant="outline"
                onClick={() => setPublishDialogOpen(true)}
                className="w-full mt-2 bg-white/5 border-white/10 text-white/70 hover:text-white hover:bg-white/10"
              >
                <UploadCloud className="w-4 h-4 mr-2" />
                {isZh ? '发布 Agent' : 'Publish Agent'}
              </Button>
            )}
          </div>

          {/* 左侧切换按钮 */}
          <div className="p-4 border-b border-white/10">
            <div className="flex space-x-1">
              <Button
                variant={sidebarMode === 'agents' ? 'default' : 'outline'}
                size="sm"
                className={`flex-1 ${sidebarMode === 'agents' ? 'bg-gradient-to-r from-orange-500 to-amber-500' : 'bg-white/5 border-white/10 text-white/70 hover:text-white hover:bg-white/10'}`}
                onClick={() => setSidebarMode('agents')}
              >
                <Brain className="w-4 h-4" />
                <span className="ml-1">{isZh ? 'AI代理' : 'AI'}</span>
              </Button>
              <Button
                variant={sidebarMode === 'workflows' ? 'default' : 'outline'}
                size="sm"
                className={`flex-1 ${sidebarMode === 'workflows' ? 'bg-gradient-to-r from-orange-500 to-amber-500' : 'bg-white/5 border-white/10 text-white/70 hover:text-white hover:bg-white/10'}`}
                onClick={() => setSidebarMode('workflows')}
              >
                <GitBranch className="w-4 h-4" />
                <span className="ml-1">{isZh ? '工作流' : 'Flow'}</span>
              </Button>
              <Button
                variant={sidebarMode === 'knowledge' ? 'default' : 'outline'}
                size="sm"
                className={`flex-1 ${sidebarMode === 'knowledge' ? 'bg-gradient-to-r from-orange-500 to-amber-500' : 'bg-white/5 border-white/10 text-white/70 hover:text-white hover:bg-white/10'}`}
                onClick={() => setSidebarMode('knowledge')}
              >
                <Database className="w-4 h-4" />
                <span className="ml-1">{isZh ? '知识库' : 'KB'}</span>
              </Button>
            </div>
          </div>

          {/* 左侧内容区域 */}
          {renderLeftSidebarContent()}

          {/* 总营收概览 */}
          <div className="p-4 border-t border-white/10 bg-gradient-to-br from-slate-900/50 to-slate-800/30 shrink-0">
            <p className="text-xs text-gray-500 mb-1">{isZh ? '总营收' : 'Total Revenue'}</p>
            <div className="text-2xl font-bold text-amber-400">${totalRevenue.toLocaleString()}</div>
            <div className="flex items-center gap-4 mt-2 text-xs text-gray-500">
              <span className="flex items-center gap-1">
                <ShoppingCart className="w-3 h-3" />
                {totalOrders} {isZh ? '订单' : 'orders'}
              </span>
              <span className="flex items-center gap-1 text-green-400">
                <TrendingUp className="w-3 h-3" />
                +23.5%
              </span>
            </div>
          </div>
        </motion.div>

        {/* 中间聊天区域 - 自适应宽度 */}
        <div className="flex-1 relative group min-h-0 flex flex-col bg-slate-900/30">
          {/* 头部 - 固定高度，包含模式切换 */}
          <div className="h-16 flex items-center justify-between px-6 bg-slate-900/30 backdrop-blur-sm shrink-0">
            <div className="flex items-center gap-3">
              {selectedProject ? (
                <>
                  <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-orange-500 to-amber-500 flex items-center justify-center shadow-lg shadow-orange-500/20">
                    <Store className="w-5 h-5 text-white" />
                  </div>
                  <div>
                    <h3 className="font-medium text-white">{selectedProject.name}</h3>
                    <p className="text-xs text-gray-300 flex items-center gap-1">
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
                className={workspaceMode === 'chat' ? 'bg-gradient-to-r from-orange-500 to-amber-500' : 'text-white/70 hover:text-white hover:bg-white/10'}
              >
                <Zap className="w-4 h-4 mr-1" />
                {isZh ? '工作台' : 'Workbench'}
              </Button>
              <Button
                variant={workspaceMode === 'coder' ? 'default' : 'ghost'}
                size="sm"
                onClick={() => setWorkspaceMode('coder')}
                className={workspaceMode === 'coder' ? 'bg-gradient-to-r from-orange-500 to-amber-500' : 'text-white/70 hover:text-white hover:bg-white/10'}
              >
                <Code className="w-4 h-4 mr-1" />
                CODER
              </Button>
              <Button
                variant={workspaceMode === 'browser' ? 'default' : 'ghost'}
                size="sm"
                onClick={() => setWorkspaceMode('browser')}
                className={workspaceMode === 'browser' ? 'bg-gradient-to-r from-orange-500 to-amber-500' : 'text-white/70 hover:text-white hover:bg-white/10'}
              >
                <Globe className="w-4 h-4 mr-1" />
                {isZh ? '浏览器' : 'Browser'}
              </Button>
              <Button
                variant={workspaceMode === 'settings' ? 'default' : 'ghost'}
                size="sm"
                onClick={() => setWorkspaceMode('settings')}
                className={workspaceMode === 'settings' ? 'bg-gradient-to-r from-orange-500 to-amber-500' : 'text-white/70 hover:text-white hover:bg-white/10'}
              >
                <Settings className="w-4 h-4 mr-1" />
                {isZh ? '参数' : 'Settings'}
              </Button>
              <Button
                variant={workspaceMode === 'full' ? 'default' : 'ghost'}
                size="sm"
                onClick={() => setWorkspaceMode('full')}
                className={workspaceMode === 'full' ? 'bg-gradient-to-r from-orange-500 to-amber-500' : 'text-white/70 hover:text-white hover:bg-white/10'}
              >
                <LayoutGrid className="w-4 h-4 mr-1" />
                {isZh ? '完整版' : 'Full Version'}
              </Button>
              <Button
                variant={workspaceMode === 'vphone' ? 'default' : 'ghost'}
                size="sm"
                onClick={() => setWorkspaceMode('vphone')}
                className={workspaceMode === 'vphone' ? 'bg-gradient-to-r from-orange-500 to-amber-500' : 'text-white/70 hover:text-white hover:bg-white/10'}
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
                    <Avatar className={`w-10 h-10 ${message.role === 'assistant' ? 'ring-2 ring-amber-500/50 shadow-lg shadow-amber-500/20' : ''}`}>
                      {message.role === 'assistant' ? (
                        <AvatarFallback className="bg-gradient-to-br from-orange-500 to-amber-500 text-white text-lg">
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
                          <span className="text-xs font-medium text-amber-400">{message.agentName}</span>
                          <Badge variant="secondary" className="text-xs bg-amber-500/20 text-amber-300 border-0">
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
                            ? 'bg-gradient-to-r from-orange-500 via-amber-500 to-yellow-500 text-white shadow-lg shadow-amber-500/20'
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
                  <Avatar className="w-10 h-10 ring-2 ring-amber-500/50 shadow-lg shadow-amber-500/20">
                    <AvatarFallback className="bg-gradient-to-br from-orange-500 to-amber-500 text-white text-lg">
                      🏪
                    </AvatarFallback>
                  </Avatar>
                  <div className="bg-slate-800/80 backdrop-blur-sm border border-white/10 p-3 rounded-2xl">
                    <div className="flex gap-1">
                      <span className="w-2 h-2 bg-amber-400 rounded-full animate-bounce shadow-[0_0_8px_rgba(251,191,36,0.6)]" style={{ animationDelay: '0ms' }} />
                      <span className="w-2 h-2 bg-amber-400 rounded-full animate-bounce shadow-[0_0_8px_rgba(251,191,36,0.6)]" style={{ animationDelay: '150ms' }} />
                      <span className="w-2 h-2 bg-amber-400 rounded-full animate-bounce shadow-[0_0_8px_rgba(251,191,36,0.6)]" style={{ animationDelay: '300ms' }} />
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
                  <Code className="w-5 h-5 text-amber-400" />
                  <h3 className="text-lg font-medium text-white">{isZh ? '代码编辑器' : 'Code Editor'}</h3>
                </div>
                <div className="flex-1 p-4 rounded-lg bg-slate-950 border border-white/10 font-mono text-sm text-gray-300 space-y-2 overflow-y-auto">
                  <div className="text-gray-500">// {isZh ? '电商自动化脚本' : 'E-commerce Automation Script'}</div>
                  <div><span className="text-amber-400">const</span> <span className="text-blue-400">storeConfig</span> = {'{'}</div>
                  <div className="pl-4"><span className="text-green-400">name</span>: <span className="text-yellow-400">'{selectedProject?.name || 'My Store'}'</span>,</div>
                  <div className="pl-4"><span className="text-green-400">products</span>: {selectedProject?.products || 150},</div>
                  <div className="pl-4"><span className="text-green-400">currency</span>: <span className="text-yellow-400">'AIZC'</span>,</div>
                  <div className="pl-4"><span className="text-green-400">autoPricing</span>: <span className="text-orange-400">true</span></div>
                  <div>{'}'};</div>
                  <div className="mt-4 text-gray-500">// {isZh ? '库存管理' : 'Inventory Management'}</div>
                  <div><span className="text-amber-400">async function</span> <span className="text-blue-400">syncInventory</span>() {'{'}</div>
                  <div className="pl-4"><span className="text-amber-400">const</span> stock = <span className="text-amber-400">await</span> fetchStockLevels();</div>
                  <div className="pl-4"><span className="text-amber-400">return</span> updateStore(stock);</div>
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
                  <Globe className="w-5 h-5 text-amber-400" />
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
                      https://gaas-platform.com/store/{selectedProject?.id || 'store-1'}
                    </div>
                  </div>
                  <div className="space-y-4 text-gray-800">
                    <div className="p-4 bg-gradient-to-r from-orange-100 to-amber-100 rounded-lg">
                      <h4 className="font-bold text-lg text-amber-800">{selectedProject?.name || (isZh ? '我的店铺' : 'My Store')}</h4>
                      <p className="text-sm text-gray-600 mt-1">{selectedProject?.description || (isZh ? 'AI驱动的智能电商店铺' : 'AI-powered smart e-commerce store')}</p>
                      <div className="flex gap-4 mt-3">
                        <div className="text-center">
                          <div className="text-2xl font-bold text-orange-600">{selectedProject?.products || 150}</div>
                          <div className="text-xs text-gray-500">{isZh ? '商品' : 'Products'}</div>
                        </div>
                        <div className="text-center">
                          <div className="text-2xl font-bold text-amber-600">{selectedProject?.revenue?.toLocaleString() || '12.5K'}</div>
                          <div className="text-xs text-gray-500">{isZh ? '收入' : 'Revenue'}</div>
                        </div>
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
                  <Settings className="w-5 h-5 text-amber-400" />
                  <h3 className="text-lg font-medium text-white">{isZh ? '店铺参数设置' : 'Store Settings'}</h3>
                </div>
                <div className="flex-1 space-y-4 overflow-y-auto">
                  <div className="flex items-center justify-between p-3 rounded-lg bg-white/5">
                    <div>
                      <div className="text-white font-medium">{isZh ? '自动定价' : 'Auto Pricing'}</div>
                      <div className="text-sm text-gray-500">{isZh ? '基于市场数据自动调整价格' : 'Automatically adjust prices based on market data'}</div>
                    </div>
                    <Switch checked={true} />
                  </div>
                  <div className="flex items-center justify-between p-3 rounded-lg bg-white/5">
                    <div>
                      <div className="text-white font-medium">{isZh ? '库存同步' : 'Inventory Sync'}</div>
                      <div className="text-sm text-gray-500">{isZh ? '实时同步多平台库存' : 'Real-time sync across platforms'}</div>
                    </div>
                    <Switch checked={true} />
                  </div>
                  <div className="flex items-center justify-between p-3 rounded-lg bg-white/5">
                    <div>
                      <div className="text-white font-medium">{isZh ? 'AI客服' : 'AI Customer Service'}</div>
                      <div className="text-sm text-gray-500">{isZh ? '自动回复客户咨询' : 'Auto-reply to customer inquiries'}</div>
                    </div>
                    <Switch checked={false} />
                  </div>
                  <div className="p-3 rounded-lg bg-white/5">
                    <div className="text-white font-medium mb-2">{isZh ? '佣金比例' : 'Commission Rate'}</div>
                    <div className="flex items-center gap-4">
                      <input type="range" className="flex-1" min="1" max="20" defaultValue={5} />
                      <span className="text-white w-12 text-right">5%</span>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>
          )}

          {/* FULL模式 - 完整电商工作台 */}
          {workspaceMode === 'full' && (
          <div className="flex-1 overflow-hidden">
            <EcommerceWorkbench onBack={() => setWorkspaceMode('chat')} />
          </div>
          )}

          {/* VPHONE模式 */}
          {workspaceMode === 'vphone' && (
          <div className="flex-1 p-6 min-h-0 overflow-hidden">
            <div className="h-full max-w-4xl mx-auto">
              <VPhoneControlCard
                workbenchType="ecommerce"
                projectId={selectedProject?.id || 'default'}
                isZh={isZh}
              />
            </div>
          </div>
          )}

          {/* 输入框 - 固定在底部 - 仅在chat模式显示 */}
          {workspaceMode === 'chat' && (
          <div className="p-4 bg-slate-900/30 backdrop-blur-sm shrink-0">
            <div className="max-w-4xl mx-auto">
              <div className="flex gap-2 items-end">
                <div className="flex-1 relative">
                  <div className="relative bg-slate-800/50 border border-white/10 rounded-2xl focus-within:border-amber-500/50 focus-within:bg-slate-800/80 transition-all duration-300">
                    <Input
                      value={inputMessage}
                      onChange={(e) => setInputMessage(e.target.value)}
                      onKeyDown={(e) => e.key === 'Enter' && !e.shiftKey && handleSendMessage()}
                      placeholder={isZh ? '输入您的问题，例如"帮我优化商品标题"...' : 'Ask anything about your store...'}
                      className="pr-20 py-4 min-h-[52px] bg-transparent border-0 focus-visible:ring-0 focus-visible:ring-offset-0 text-gray-100 placeholder:text-gray-500"
                    />
                    <div className="absolute right-2 top-1/2 -translate-y-1/2 flex gap-1">
                      <Button variant="ghost" size="icon" className="h-8 w-8 text-white/70 hover:text-white hover:bg-white/10">
                        <Paperclip className="w-4 h-4" />
                      </Button>
                      <Button variant="ghost" size="icon" className="h-8 w-8 text-white/70 hover:text-white hover:bg-white/10">
                        <Mic className="w-4 h-4" />
                      </Button>
                    </div>
                  </div>
                </div>
                <Button
                  onClick={handleSendMessage}
                  disabled={!inputMessage.trim() || isTyping}
                  className="h-[52px] px-4 bg-gradient-to-r from-orange-500 via-amber-500 to-yellow-500 hover:opacity-90 text-white shadow-lg shadow-amber-500/20 transition-all duration-300 hover:shadow-xl hover:shadow-amber-500/30 rounded-xl disabled:opacity-50"
                >
                  <Send className="w-5 h-5" />
                </Button>
              </div>
              <p className="text-xs text-center text-gray-500 mt-2">
                {isZh ? 'AI助手可以帮您管理店铺、优化商品、策划活动和处理客服' : 'AI assistants can help manage store, optimize products, plan campaigns, and handle customer service'}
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
          className="w-80 bg-slate-900/50 border-l border-white/10 flex flex-col backdrop-blur-xl h-full"
        >
          {/* 右侧切换按钮 */}
          <div className="border-b border-white/10 p-4">
            <div className="flex space-x-1">
              <Button
                variant={rightSidebarMode === 'team' ? 'default' : 'outline'}
                size="sm"
                className={`flex-1 ${rightSidebarMode === 'team' ? 'bg-gradient-to-r from-orange-500 to-amber-500' : 'bg-white/5 border-white/10 text-white/70 hover:text-white hover:bg-white/10'}`}
                onClick={() => setRightSidebarMode('team')}
              >
                <Users className="w-4 h-4" />
                <span className="ml-1">{isZh ? 'AI团队' : 'Team'}</span>
              </Button>
              <Button
                variant={rightSidebarMode === 'resources' ? 'default' : 'outline'}
                size="sm"
                className={`flex-1 ${rightSidebarMode === 'resources' ? 'bg-gradient-to-r from-orange-500 to-amber-500' : 'bg-white/5 border-white/10 text-white/70 hover:text-white hover:bg-white/10'}`}
                onClick={() => setRightSidebarMode('resources')}
              >
                <Library className="w-4 h-4" />
                <span className="ml-1">{isZh ? '商品库' : 'Products'}</span>
              </Button>
              <Button
                variant={rightSidebarMode === 'data' ? 'default' : 'outline'}
                size="sm"
                className={`flex-1 ${rightSidebarMode === 'data' ? 'bg-gradient-to-r from-orange-500 to-amber-500' : 'bg-white/5 border-white/10 text-white/70 hover:text-white hover:bg-white/10'}`}
                onClick={() => setRightSidebarMode('data')}
              >
                <PieChart className="w-4 h-4" />
                <span className="ml-1">{isZh ? '订单' : 'Orders'}</span>
              </Button>
            </div>
          </div>

          {/* 右侧内容区域 */}
          {renderRightSidebarContent()}

          {/* AI营销开关和快捷操作 */}
          <div className="border-t border-white/10 bg-gradient-to-br from-slate-900/50 to-slate-800/30 shrink-0 p-4">
            {/* AI营销开关 */}
            <div className="flex items-center justify-between mb-4">
              <div className="flex items-center gap-3">
                <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-orange-500 to-amber-500 flex items-center justify-center shadow-lg shadow-orange-500/20">
                  <Megaphone className="w-5 h-5 text-white" />
                </div>
                <div>
                  <p className="font-medium text-sm text-white">{isZh ? 'AI精准营销' : 'AI Marketing'}</p>
                  <p className="text-xs text-gray-300">{isZh ? '基于联邦学习' : 'Federated Learning'}</p>
                </div>
              </div>
              <Switch
                checked={aiMarketingEnabled}
                onCheckedChange={setAiMarketingEnabled}
                className="data-[state=checked]:bg-amber-500"
              />
            </div>

            {/* 快捷操作 */}
            <h3 className="font-semibold mb-3 flex items-center gap-2 text-white">
              <Zap className="w-4 h-4 text-amber-400" />
              {isZh ? '快捷操作' : 'Quick Actions'}
            </h3>
            <div className="grid grid-cols-2 gap-2">
              <Button
                variant="outline"
                className="h-auto py-2 text-xs border-white/10 bg-slate-800/30 hover:bg-slate-800/50 hover:border-amber-500/30 text-gray-300 hover:text-white transition-all duration-300"
                onClick={() => setWorkspaceMode('full')}
              >
                <LayoutGrid className="w-3 h-3 mr-1 text-amber-400" />
                {isZh ? '完整版' : 'Full Version'}
              </Button>
              <Button variant="outline" className="h-auto py-2 text-xs border-white/10 bg-slate-800/30 hover:bg-slate-800/50 hover:border-amber-500/30 text-gray-300 hover:text-white transition-all duration-300">
                <PenTool className="w-3 h-3 mr-1 text-amber-400" />
                {isZh ? '优化标题' : 'Optimize'}
              </Button>
              <Button variant="outline" className="h-auto py-2 text-xs border-white/10 bg-slate-800/30 hover:bg-slate-800/50 hover:border-amber-500/30 text-gray-300 hover:text-white transition-all duration-300">
                <Tag className="w-3 h-3 mr-1 text-amber-400" />
                {isZh ? '创建活动' : 'Campaign'}
              </Button>
              <Button variant="outline" className="h-auto py-2 text-xs border-white/10 bg-slate-800/30 hover:bg-slate-800/50 hover:border-amber-500/30 text-gray-300 hover:text-white transition-all duration-300">
                <Headphones className="w-3 h-3 mr-1 text-amber-400" />
                {isZh ? '客服' : 'Support'}
              </Button>
              <Button variant="outline" className="h-auto py-2 text-xs border-white/10 bg-slate-800/30 hover:bg-slate-800/50 hover:border-amber-500/30 text-gray-300 hover:text-white transition-all duration-300">
                <BarChart3 className="w-3 h-3 mr-1 text-amber-400" />
                {isZh ? '数据分析' : 'Analytics'}
              </Button>
              <Button variant="outline" className="h-auto py-2 text-xs border-white/10 bg-slate-800/30 hover:bg-slate-800/50 hover:border-amber-500/30 text-gray-300 hover:text-white transition-all duration-300">
                <ArrowRight className="w-3 h-3 mr-1 text-amber-400" />
                {isZh ? '更多' : 'More'}
              </Button>
            </div>
          </div>
        </motion.div>
      </div>

      {/* 创建项目对话框 */}
      <Dialog open={createDialogOpen} onOpenChange={setCreateDialogOpen}>
        <DialogContent className="bg-slate-900 border-white/10">
          <DialogHeader>
            <DialogTitle className="text-white">{isZh ? '新建电商项目' : 'New E-commerce Project'}</DialogTitle>
            <DialogDescription className="text-gray-400">
              {isZh ? '创建一个新的电商项目或活动' : 'Create a new e-commerce project or campaign'}
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-4 py-4">
            <div className="space-y-2">
              <label className="text-sm font-medium text-white">{isZh ? '项目名称' : 'Project Name'}</label>
              <Input
                value={newProjectName}
                onChange={(e) => setNewProjectName(e.target.value)}
                placeholder={isZh ? '例如：春季大促' : 'e.g., Spring Sale'}
                className="bg-slate-800/50 border-white/10 focus:border-amber-500/50 text-white placeholder:text-gray-500"
              />
            </div>
            <div className="space-y-2">
              <label className="text-sm font-medium text-white">{isZh ? '描述' : 'Description'}</label>
              <Input
                value={newProjectDesc}
                onChange={(e) => setNewProjectDesc(e.target.value)}
                placeholder={isZh ? '描述您的项目...' : 'Describe your project...'}
                className="bg-slate-800/50 border-white/10 focus:border-amber-500/50 text-white placeholder:text-gray-500"
              />
            </div>
          </div>
          <div className="flex justify-end gap-2">
            <Button variant="outline" onClick={() => setCreateDialogOpen(false)} className="border-white/10 text-gray-300 hover:bg-white/10 hover:text-white">
              {isZh ? '取消' : 'Cancel'}
            </Button>
            <Button onClick={handleCreateProject} className="bg-gradient-to-r from-orange-500 via-amber-500 to-yellow-500 hover:opacity-90 text-white shadow-lg shadow-amber-500/20">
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
          workbenchType="ecommerce"
          sourceAgentId={selectedProject.id}
          sourceAgentName={selectedProject.name}
        />
      )}
    </div>
  );
}

// 添加 channels 和 bindings 配置
const channels = {
  dingtalk: {
    enabled: true
  }
};

const bindings = [
  {
    path: "sidebarMode",
    target: "agents"
  }
];
