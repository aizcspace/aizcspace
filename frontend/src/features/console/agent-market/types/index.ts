/**
 * Agent Market Types - Agent市场类型定义
 *
 * 用户在各工作台创建的Agent可以发布到Agent市场
 * 其他用户可以购买并使用这些Agent
 */

// Agent发布状态
export type PublishStatus = 'draft' | 'pending' | 'published' | 'rejected' | 'suspended';

// Agent运行状态
export type AgentRuntimeStatus = 'running' | 'stopped' | 'error' | 'deploying';

// K8S服务状态
export type K8sServiceStatus = 'pending' | 'running' | 'failed' | 'terminating';

// 定价类型
export type PricingType = 'free' | 'one_time' | 'subscription' | 'pay_per_use';

// 工作台类型
export type WorkbenchType = 'dev' | 'financial' | 'video' | 'ecommerce' | 'marketing';

// Agent组件类型
export interface AgentComponent {
  id: string;
  type: 'tool' | 'mcp' | 'skill' | 'agent';
  name: string;
  description: string;
  version: string;
  config?: Record<string, any>;
}

// Agent演示配置
export interface AgentDemo {
  enabled: boolean;
  demoInputs: DemoInput[];
  demoVideoUrl?: string;
  demoScreenshots: string[];
  description: string;
}

// 演示输入示例
export interface DemoInput {
  id: string;
  label: string;
  placeholder: string;
  value: string;
  type: 'text' | 'textarea' | 'select' | 'file';
  options?: { label: string; value: string }[];
}

// K8S服务配置
export interface K8sServiceConfig {
  serviceName: string;
  namespace: string;
  podId: string;
  endpoint: string;
  port: number;
  status: K8sServiceStatus;
  createdAt: string;
  lastHealthCheck?: string;
  replicas: number;
  resources: {
    cpu: string;
    memory: string;
    gpu?: string;
  };
}

// 定价配置
export interface PricingConfig {
  type: PricingType;
  price: number; // AIZC价格
  currency: 'AIZC';
  subscriptionPeriod?: 'monthly' | 'yearly';
  trialDays?: number;
  usageLimit?: number; // pay_per_use的包含次数
}

// 市场Agent（已发布的Agent）
export interface MarketAgent {
  id: string;
  name: string;
  description: string;
  shortDescription: string;
  icon?: string;
  coverImage?: string;

  // 发布信息
  publisherId: string;
  publisherName: string;
  publisherAvatar?: string;
  workbenchType: WorkbenchType;
  publishStatus: PublishStatus;

  // 版本信息
  version: string;
  currentVersionId: string;
  versions: AgentVersion[];

  // 组件配置
  components: AgentComponent[];

  // 演示配置
  demo: AgentDemo;

  // 定价
  pricing: PricingConfig;

  // K8S服务
  k8sService?: K8sServiceConfig;

  // 统计
  stats: AgentStats;

  // 评价
  reviews: AgentReview[];
  rating: number;

  // 时间戳
  createdAt: string;
  updatedAt: string;
  publishedAt?: string;

  // 标签
  tags: string[];
  category: string;
}

// Agent版本
export interface AgentVersion {
  id: string;
  version: string;
  changelog: string;
  components: AgentComponent[];
  status: 'draft' | 'published' | 'deprecated';
  createdAt: string;
  publishedAt?: string;
}

// Agent统计
export interface AgentStats {
  totalSales: number;
  totalRevenue: number; // AIZC
  activeUsers: number;
  totalExecutions: number;
  avgResponseTime: number;
  successRate: number;
}

// Agent评价
export interface AgentReview {
  id: string;
  userId: string;
  userName: string;
  userAvatar?: string;
  rating: number;
  comment: string;
  createdAt: string;
  helpful: number;
}

// 用户购买的Agent
export interface UserAgent {
  id: string;
  marketAgentId: string;
  name: string;
  description: string;
  icon?: string;

  // 购买信息
  purchasePrice: number;
  purchaseDate: string;
  expiryDate?: string; // 订阅制过期时间
  usageCount: number;
  usageLimit?: number;

  // 运行时状态
  runtimeStatus: AgentRuntimeStatus;
  k8sService?: K8sServiceConfig;

  // 配置
  customConfig: Record<string, any>;

  // 时间戳
  createdAt: string;
  updatedAt: string;
  lastUsedAt?: string;
}

// 发布Agent请求
export interface PublishAgentRequest {
  name: string;
  description: string;
  shortDescription: string;
  workbenchType: WorkbenchType;
  sourceAgentId: string; // 源Agent ID

  // 组件
  components: AgentComponent[];

  // 演示
  demo: AgentDemo;

  // 定价
  pricing: PricingConfig;

  // 分类和标签
  category: string;
  tags: string[];

  // 封面
  coverImage?: string;
}

// 更新发布Agent请求
export interface UpdatePublishedAgentRequest {
  name?: string;
  description?: string;
  shortDescription?: string;
  demo?: Partial<AgentDemo>;
  pricing?: Partial<PricingConfig>;
  category?: string;
  tags?: string[];
  coverImage?: string;
}

// 创建新版本请求
export interface CreateVersionRequest {
  version: string;
  changelog: string;
  components: AgentComponent[];
}

// Agent运行时日志
export interface AgentRuntimeLog {
  id: string;
  agentId: string;
  level: 'info' | 'warning' | 'error' | 'debug';
  message: string;
  metadata?: Record<string, any>;
  timestamp: string;
}

// Agent执行记录
export interface AgentExecution {
  id: string;
  userAgentId: string;
  marketAgentId: string;
  input: Record<string, any>;
  output?: Record<string, any>;
  status: 'pending' | 'running' | 'completed' | 'failed';
  duration: number;
  cost: number; // AIZC消耗
  createdAt: string;
  completedAt?: string;
}

// 工作台配置映射
export const WORKBENCH_CONFIG: Record<WorkbenchType, {
  name: { zh: string; en: string };
  color: string;
  icon: string;
  gradient: string;
}> = {
  dev: {
    name: { zh: '开发工作台', en: 'Dev Workbench' },
    color: 'blue',
    icon: 'Code',
    gradient: 'from-blue-500 to-cyan-500'
  },
  financial: {
    name: { zh: '金融工作台', en: 'Financial Workbench' },
    color: 'cyan',
    icon: 'LineChart',
    gradient: 'from-cyan-500 to-blue-500'
  },
  video: {
    name: { zh: '视频工作台', en: 'Video Workbench' },
    color: 'pink',
    icon: 'Video',
    gradient: 'from-red-500 to-pink-500'
  },
  ecommerce: {
    name: { zh: '电商工作台', en: 'E-commerce Workbench' },
    color: 'amber',
    icon: 'ShoppingBag',
    gradient: 'from-orange-500 to-amber-500'
  },
  marketing: {
    name: { zh: '营销工作台', en: 'Marketing Workbench' },
    color: 'purple',
    icon: 'Megaphone',
    gradient: 'from-purple-500 to-pink-500'
  }
};

// 分类列表
export const AGENT_CATEGORIES = [
  { id: 'productivity', name: { zh: '生产力', en: 'Productivity' } },
  { id: 'development', name: { zh: '开发', en: 'Development' } },
  { id: 'finance', name: { zh: '金融', en: 'Finance' } },
  { id: 'marketing', name: { zh: '营销', en: 'Marketing' } },
  { id: 'content', name: { zh: '内容创作', en: 'Content Creation' } },
  { id: 'analysis', name: { zh: '数据分析', en: 'Data Analysis' } },
  { id: 'automation', name: { zh: '自动化', en: 'Automation' } },
  { id: 'customer_service', name: { zh: '客服', en: 'Customer Service' } },
  { id: 'research', name: { zh: '研究', en: 'Research' } },
  { id: 'other', name: { zh: '其他', en: 'Other' } }
];

// 定价类型配置
export const PRICING_TYPE_CONFIG: Record<PricingType, {
  name: { zh: string; en: string };
  description: { zh: string; en: string };
  icon: string;
}> = {
  free: {
    name: { zh: '免费', en: 'Free' },
    description: { zh: '完全免费使用', en: 'Free to use' },
    icon: 'Gift'
  },
  one_time: {
    name: { zh: '一次性购买', en: 'One-time Purchase' },
    description: { zh: '一次性付费，永久使用', en: 'Pay once, use forever' },
    icon: 'ShoppingCart'
  },
  subscription: {
    name: { zh: '订阅制', en: 'Subscription' },
    description: { zh: '按月或按年订阅', en: 'Monthly or yearly subscription' },
    icon: 'RefreshCw'
  },
  pay_per_use: {
    name: { zh: '按次付费', en: 'Pay Per Use' },
    description: { zh: '每次使用单独付费', en: 'Pay for each use' },
    icon: 'Zap'
  }
};
