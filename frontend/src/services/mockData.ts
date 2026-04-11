/**
 * GAAS Platform - 模拟数据服务
 *
 * 注意：此文件中的所有数据都是模拟数据，仅用于前端开发和演示。
 * 后端开发完成后，需要：
 * 1. 移除相关模拟数据导入
 * 2. 替换为真实 API 调用
 * 3. 删除此文件
 *
 * 后端对接指南：
 * - 所有数据类型定义在 types/ 目录
 * - API 调用使用 services/api.ts
 * - 模拟数据前缀为 MOCK_
 */

// ===== 钱包模拟数据 =====
export interface WalletData {
  address: string;
  chain: 'aptos' | 'ethereum' | 'solana';
  balance: number;
  symbol: string;
  usdValue: number;
  isPrimary: boolean;
}

export interface Transaction {
  id: string;
  type: 'send' | 'receive' | 'swap' | 'stake';
  amount: number;
  symbol: string;
  from: string;
  to: string;
  status: 'pending' | 'success' | 'failed';
  timestamp: string;
  hash: string;
}

// 使用 as const 确保类型推断更准确
export const MOCK_WALLETS = [
  { address: '0x1234567890abcdef1234567890abcdef12345678', chain: 'aptos' as const, balance: 12500.50, symbol: 'AIZC', usdValue: 12500.50, isPrimary: true },
  { address: '0xabcdef1234567890abcdef1234567890abcdef12', chain: 'ethereum' as const, balance: 5.2, symbol: 'ETH', usdValue: 15600.00, isPrimary: false },
  { address: '0x7890abcdef1234567890abcdef1234567890abcd', chain: 'solana' as const, balance: 150.5, symbol: 'SOL', usdValue: 22575.00, isPrimary: false },
] satisfies WalletData[];

export const MOCK_TRANSACTIONS: Transaction[] = [
  { id: 'tx-001', type: 'receive', amount: 1000, symbol: 'AIZC', from: '0xaaaa...bbbb', to: '0x1234...5678', status: 'success', timestamp: '2026-03-22T10:30:00Z', hash: '0xabc123...' },
  { id: 'tx-002', type: 'send', amount: 500, symbol: 'AIZC', from: '0x1234...5678', to: '0xcccc...dddd', status: 'success', timestamp: '2026-03-21T15:20:00Z', hash: '0xdef456...' },
  { id: 'tx-003', type: 'swap', amount: 1.5, symbol: 'ETH', from: '0x1234...5678', to: '0xeeee...ffff', status: 'pending', timestamp: '2026-03-21T09:10:00Z', hash: '0xghi789...' },
  { id: 'tx-004', type: 'stake', amount: 2000, symbol: 'AIZC', from: '0x1234...5678', to: '0xstaking...', status: 'success', timestamp: '2026-03-20T18:45:00Z', hash: '0xjkl012...' },
  { id: 'tx-005', type: 'receive', amount: 0.5, symbol: 'ETH', from: '0x1111...2222', to: '0x1234...5678', status: 'success', timestamp: '2026-03-19T12:00:00Z', hash: '0xmno345...' },
];

// ===== 知识库模拟数据 =====
export interface KnowledgeBase {
  id: string;
  name: string;
  description: string;
  documentCount: number;
  size: number; // MB
  lastUpdated: string;
  status: 'active' | 'indexing' | 'error';
}

export interface KnowledgeDocument {
  id: string;
  name: string;
  type: 'pdf' | 'doc' | 'txt' | 'md';
  size: number;
  uploadDate: string;
  status: 'processed' | 'processing' | 'error';
}

export const MOCK_KNOWLEDGE_BASES: KnowledgeBase[] = [
  { id: 'kb-001', name: 'AI 研发文档', description: '人工智能研发相关技术文档', documentCount: 156, size: 256.5, lastUpdated: '2026-03-22T08:00:00Z', status: 'active' },
  { id: 'kb-002', name: '区块链白皮书', description: '区块链项目白皮书和技术文档', documentCount: 45, size: 128.2, lastUpdated: '2026-03-21T14:30:00Z', status: 'active' },
  { id: 'kb-003', name: '产品需求文档', description: '产品设计和需求分析文档', documentCount: 89, size: 64.8, lastUpdated: '2026-03-20T16:00:00Z', status: 'indexing' },
  { id: 'kb-004', name: '智能合约文档', description: 'Move 智能合约开发文档', documentCount: 234, size: 312.4, lastUpdated: '2026-03-19T10:00:00Z', status: 'active' },
];

export const MOCK_KNOWLEDGE_DOCUMENTS: KnowledgeDocument[] = [
  { id: 'doc-001', name: 'GPT-4 技术报告.pdf', type: 'pdf', size: 15.2, uploadDate: '2026-03-22T09:00:00Z', status: 'processed' },
  { id: 'doc-002', name: 'Aptos 开发指南.md', type: 'md', size: 2.5, uploadDate: '2026-03-22T08:30:00Z', status: 'processed' },
  { id: 'doc-003', name: '项目架构设计.docx', type: 'doc', size: 8.7, uploadDate: '2026-03-21T16:00:00Z', status: 'processing' },
  { id: 'doc-004', name: 'API 文档.txt', type: 'txt', size: 1.2, uploadDate: '2026-03-21T10:00:00Z', status: 'processed' },
  { id: 'doc-005', name: '智能合约安全审计.pdf', type: 'pdf', size: 22.1, uploadDate: '2026-03-20T14:00:00Z', status: 'processed' },
];

// ===== 人才市场模拟数据 =====
export interface Job {
  id: string;
  title: string;
  company: string;
  location: string;
  type: 'full-time' | 'part-time' | 'contract' | 'freelance';
  salary: string;
  skills: string[];
  postedDate: string;
  applicants: number;
  status: 'active' | 'closed' | 'paused';
  // Extended fields for talent market
  aizcSalary?: string;
  projectTokenSalary?: string;
  projectTokenStakeDuration?: string;
  experience?: string;
  description?: string;
  requirements?: string[];
  benefits?: string[];
  postedAt?: string;
  deadline?: string;
  views?: number;
  isRemote?: boolean;
  isUrgent?: boolean;
  isFeatured?: boolean;
  projectId?: string;
  project?: {
    id: string;
    name: string;
    description: string;
  };
  employer?: {
    id: string;
    name: string;
    avatar: string;
    rating: number;
    verified: boolean;
  };
}

export interface Talent {
  id: string;
  name: string;
  title: string;
  avatar: string;
  skills: string[];
  hourlyRate: number;
  rating: number;
  projects: number;
  location: string;
  availability: 'available' | 'busy' | 'unavailable';
  // Extended fields
  experience?: number;
  hourlyRateStr?: string;
  completedJobs?: number;
  successRate?: number;
  bio?: string;
  portfolio?: string[];
  participatedProjects?: {
    id: string;
    name: string;
    description: string;
    role: string;
    duration: string;
    status: 'completed' | 'ongoing' | 'cancelled';
  }[];
  verified?: boolean;
  isOnline?: boolean;
}

export const MOCK_JOBS: Job[] = [
  {
    id: 'job-001',
    title: '高级智能合约工程师',
    company: 'GAAS Labs',
    location: '远程',
    type: 'full-time',
    salary: '20,000-30,000 AIZC',
    aizcSalary: '20,000-30,000 AIZC/月',
    projectTokenSalary: '50,000 PROJECT/年',
    projectTokenStakeDuration: '12个月线性释放',
    skills: ['Move', 'Solidity', 'Rust'],
    postedDate: '2026-03-22T08:00:00Z',
    applicants: 23,
    status: 'active',
    experience: '5年以上',
    description: '负责开发和优化区块链智能合约，确保合约安全性和性能',
    requirements: ['精通Move语言', '有DeFi项目经验', '熟悉智能合约安全审计'],
    benefits: ['远程工作', '股票期权', '灵活工作时间'],
    postedAt: '2026-03-22T08:00:00Z',
    deadline: '2026-04-22T00:00:00Z',
    views: 456,
    isRemote: true,
    isUrgent: true,
    isFeatured: true,
    employer: {
      id: 'emp-001',
      name: 'GAAS Labs',
      avatar: 'https://api.dicebear.com/7.x/identicon/svg?seed=gaas',
      rating: 4.9,
      verified: true
    }
  },
  {
    id: 'job-002',
    title: 'AI 算法工程师',
    company: 'AI Innovation',
    location: '北京',
    type: 'full-time',
    salary: '25,000-40,000 AIZC',
    aizcSalary: '25,000-40,000 AIZC/月',
    projectTokenSalary: '30,000 PROJECT/年',
    projectTokenStakeDuration: '6个月锁定期',
    skills: ['Python', 'PyTorch', 'LLM'],
    postedDate: '2026-03-21T14:00:00Z',
    applicants: 45,
    status: 'active',
    experience: '3-5年',
    description: '开发和优化大规模语言模型，推动AI技术创新',
    requirements: ['深度学习经验', '熟悉Transformer架构', '有NLP项目经验'],
    benefits: ['五险一金', '年度体检', '技术培训'],
    postedAt: '2026-03-21T14:00:00Z',
    views: 678,
    isRemote: false,
    isUrgent: false,
    isFeatured: true,
    employer: {
      id: 'emp-002',
      name: 'AI Innovation',
      avatar: 'https://api.dicebear.com/7.x/identicon/svg?seed=ai',
      rating: 4.7,
      verified: true
    }
  },
  {
    id: 'job-003',
    title: '前端开发工程师',
    company: 'Web3 Startup',
    location: '上海',
    type: 'contract',
    salary: '15,000-20,000 AIZC',
    aizcSalary: '15,000-20,000 AIZC/月',
    skills: ['React', 'TypeScript', 'Web3'],
    postedDate: '2026-03-20T10:00:00Z',
    applicants: 12,
    status: 'active',
    experience: '2-3年',
    description: '开发高性能Web3应用前端，优化用户体验',
    requirements: ['精通React', '熟悉Web3.js', '有DeFi UI开发经验'],
    benefits: ['项目奖金', '远程友好'],
    postedAt: '2026-03-20T10:00:00Z',
    views: 234,
    isRemote: true,
    isUrgent: false,
    employer: {
      id: 'emp-003',
      name: 'Web3 Startup',
      avatar: 'https://api.dicebear.com/7.x/identicon/svg?seed=web3',
      rating: 4.5,
      verified: false
    }
  },
  {
    id: 'job-004',
    title: '产品经理',
    company: 'DeFi Protocol',
    location: '深圳',
    type: 'full-time',
    salary: '18,000-25,000 AIZC',
    aizcSalary: '18,000-25,000 AIZC/月',
    projectTokenSalary: '40,000 PROJECT/年',
    projectTokenStakeDuration: '12个月线性释放',
    skills: ['DeFi', 'Product', 'Web3'],
    postedDate: '2026-03-19T16:00:00Z',
    applicants: 8,
    status: 'active',
    experience: '4年以上',
    description: '负责DeFi产品规划和设计，推动产品落地',
    requirements: ['DeFi产品经验', '数据驱动思维', '优秀的沟通能力'],
    benefits: ['股权激励', '弹性工作', '团队旅游'],
    postedAt: '2026-03-19T16:00:00Z',
    views: 189,
    isRemote: false,
    employer: {
      id: 'emp-004',
      name: 'DeFi Protocol',
      avatar: 'https://api.dicebear.com/7.x/identicon/svg?seed=defi',
      rating: 4.8,
      verified: true
    }
  },
  {
    id: 'job-005',
    title: 'DevOps 工程师',
    company: 'Cloud Native',
    location: '远程',
    type: 'part-time',
    salary: '10,000-15,000 AIZC',
    aizcSalary: '10,000-15,000 AIZC/月',
    skills: ['Kubernetes', 'Docker', 'CI/CD'],
    postedDate: '2026-03-18T09:00:00Z',
    applicants: 15,
    status: 'active',
    experience: '2年以上',
    description: '构建和维护云原生基础设施，优化部署流程',
    requirements: ['K8s运维经验', '熟悉Terraform', '有AWS/GCP经验'],
    benefits: ['远程工作', '学习津贴'],
    postedAt: '2026-03-18T09:00:00Z',
    views: 312,
    isRemote: true,
    employer: {
      id: 'emp-005',
      name: 'Cloud Native',
      avatar: 'https://api.dicebear.com/7.x/identicon/svg?seed=cloud',
      rating: 4.6,
      verified: true
    }
  },
];

export const MOCK_TALENTS: Talent[] = [
  {
    id: 'talent-001',
    name: '张三',
    title: '智能合约专家',
    avatar: 'https://api.dicebear.com/7.x/avataaars/svg?seed=1',
    skills: ['Move', 'Solidity', 'DeFi'],
    hourlyRate: 150,
    hourlyRateStr: '150 AIZC/小时',
    rating: 4.9,
    projects: 45,
    completedJobs: 45,
    location: '北京',
    availability: 'available',
    experience: 5,
    successRate: 98,
    bio: '5年智能合约开发经验，专注DeFi协议开发',
    portfolio: ['https://github.com/example/defi-protocol'],
    verified: true,
    isOnline: true,
    participatedProjects: [
      {
        id: 'proj-001',
        name: 'DeFi DEX Protocol',
        description: '去中心化交易所协议开发',
        role: '首席合约工程师',
        duration: '6个月',
        status: 'completed'
      }
    ]
  },
  {
    id: 'talent-002',
    name: '李四',
    title: 'AI 研究员',
    avatar: 'https://api.dicebear.com/7.x/avataaars/svg?seed=2',
    skills: ['Python', 'PyTorch', 'NLP'],
    hourlyRate: 200,
    hourlyRateStr: '200 AIZC/小时',
    rating: 4.8,
    projects: 32,
    completedJobs: 32,
    location: '上海',
    availability: 'available',
    experience: 4,
    successRate: 95,
    bio: 'AI博士，专注于大语言模型研究和应用',
    verified: true,
    isOnline: false,
  },
  {
    id: 'talent-003',
    name: '王五',
    title: '全栈工程师',
    avatar: 'https://api.dicebear.com/7.x/avataaars/svg?seed=3',
    skills: ['React', 'Node.js', 'PostgreSQL'],
    hourlyRate: 120,
    hourlyRateStr: '120 AIZC/小时',
    rating: 4.7,
    projects: 28,
    completedJobs: 28,
    location: '深圳',
    availability: 'busy',
    experience: 3,
    successRate: 92,
    bio: '全栈开发工程师，擅长构建高性能Web应用',
    verified: false,
    isOnline: true,
  },
  {
    id: 'talent-004',
    name: '赵六',
    title: '产品经理',
    avatar: 'https://api.dicebear.com/7.x/avataaars/svg?seed=4',
    skills: ['DeFi', 'Web3', 'Agile'],
    hourlyRate: 100,
    hourlyRateStr: '100 AIZC/小时',
    rating: 4.9,
    projects: 50,
    completedJobs: 50,
    location: '杭州',
    availability: 'available',
    experience: 6,
    successRate: 97,
    bio: '资深产品经理，多个成功Web3产品从0到1经验',
    verified: true,
    isOnline: true,
  },
  {
    id: 'talent-005',
    name: '钱七',
    title: 'UI/UX 设计师',
    avatar: 'https://api.dicebear.com/7.x/avataaars/svg?seed=5',
    skills: ['Figma', 'UI', 'UX'],
    hourlyRate: 130,
    hourlyRateStr: '130 AIZC/小时',
    rating: 4.8,
    projects: 38,
    completedJobs: 38,
    location: '成都',
    availability: 'available',
    experience: 4,
    successRate: 94,
    bio: '专注Web3和DeFi产品的用户体验设计',
    verified: true,
    isOnline: false,
  },
];

// ===== 组织模拟数据 =====
export interface Organization {
  id: string;
  name: string;
  description: string;
  logo: string;
  members: number;
  projects: number;
  createdAt: string;
  role: 'owner' | 'admin' | 'member';
}

export const MOCK_ORGANIZATIONS: Organization[] = [
  { id: 'org-001', name: 'GAAS Labs', description: 'AI 和区块链技术研发实验室', logo: 'https://api.dicebear.com/7.x/identicon/svg?seed=org1', members: 45, projects: 12, createdAt: '2026-01-15T00:00:00Z', role: 'owner' },
  { id: 'org-002', name: 'Web3 Collective', description: '去中心化应用开发团队', logo: 'https://api.dicebear.com/7.x/identicon/svg?seed=org2', members: 28, projects: 8, createdAt: '2026-02-01T00:00:00Z', role: 'admin' },
  { id: 'org-003', name: 'AI Innovation Hub', description: 'AI 创新研究中心', logo: 'https://api.dicebear.com/7.x/identicon/svg?seed=org3', members: 67, projects: 23, createdAt: '2026-02-15T00:00:00Z', role: 'member' },
];

// ===== 运行趋势模拟数据 =====
export interface RunTrendData {
  date: string;
  executions: number;
  success: number;
  failed: number;
}

export const MOCK_RUN_TRENDS: RunTrendData[] = [
  { date: '03/09', executions: 245, success: 238, failed: 7 },
  { date: '03/10', executions: 267, success: 260, failed: 7 },
  { date: '03/11', executions: 289, success: 280, failed: 9 },
  { date: '03/12', executions: 312, success: 305, failed: 7 },
  { date: '03/13', executions: 298, success: 290, failed: 8 },
  { date: '03/14', executions: 334, success: 328, failed: 6 },
  { date: '03/15', executions: 356, success: 350, failed: 6 },
  { date: '03/16', executions: 378, success: 370, failed: 8 },
  { date: '03/17', executions: 345, success: 340, failed: 5 },
  { date: '03/18', executions: 389, success: 382, failed: 7 },
  { date: '03/19', executions: 401, success: 395, failed: 6 },
  { date: '03/20', executions: 423, success: 415, failed: 8 },
  { date: '03/21', executions: 445, success: 438, failed: 7 },
  { date: '03/22', executions: 412, success: 405, failed: 7 },
];

// ===== Launchpad 模拟数据 =====
export interface LaunchpadProject {
  id: string;
  name: string;
  symbol: string;
  description: string;
  targetAmount: number;
  raisedAmount: number;
  participants: number;
  endDate: string;
  status: 'active' | 'upcoming' | 'ended';
  image: string;
}

export const MOCK_LAUNCHPAD_PROJECTS: LaunchpadProject[] = [
  { id: 'lp-001', name: 'AI Chain', symbol: 'AIC', description: '去中心化 AI 计算网络', targetAmount: 5000000, raisedAmount: 3600000, participants: 2456, endDate: '2026-03-25T00:00:00Z', status: 'active', image: 'https://api.dicebear.com/7.x/shapes/svg?seed=1' },
  { id: 'lp-002', name: 'Data Verse', symbol: 'DV', description: '去中心化数据存储协议', targetAmount: 3000000, raisedAmount: 1800000, participants: 1234, endDate: '2026-03-28T00:00:00Z', status: 'active', image: 'https://api.dicebear.com/7.x/shapes/svg?seed=2' },
  { id: 'lp-003', name: 'Compute Grid', symbol: 'CG', description: '分布式计算网络', targetAmount: 4000000, raisedAmount: 4200000, participants: 1890, endDate: '2026-03-20T00:00:00Z', status: 'ended', image: 'https://api.dicebear.com/7.x/shapes/svg?seed=3' },
];

// ===== 代币经济模拟数据 =====
export interface TokenEconomyData {
  totalSupply: number;
  circulatingSupply: number;
  stakedAmount: number;
  stakingApy: number;
  price: number;
  priceChange24h: number;
  volume24h: number;
  marketCap: number;
}

export const MOCK_TOKEN_ECONOMY: TokenEconomyData = {
  totalSupply: 1000000000,
  circulatingSupply: 450000000,
  stakedAmount: 250000000,
  stakingApy: 12.5,
  price: 0.125,
  priceChange24h: 5.2,
  volume24h: 2500000,
  marketCap: 56250000,
};

// ===== 个人设置模拟数据 =====
export interface UserProfile {
  id: string;
  username: string;
  email: string;
  displayName: string;
  bio: string;
  avatar: string;
  timezone: string;
  language: 'zh' | 'en';
  theme: 'light' | 'dark' | 'system';
  emailVerified: boolean;
  twoFactorEnabled: boolean;
}

export const MOCK_USER_PROFILE: UserProfile = {
  id: 'user-001',
  username: 'gaasuser',
  email: 'user@gaas-platform.com',
  displayName: 'GAAS User',
  bio: 'Web3 和 AI 技术爱好者',
  avatar: 'https://api.dicebear.com/7.x/avataaars/svg?seed=user',
  timezone: 'Asia/Shanghai',
  language: 'zh',
  theme: 'dark',
  emailVerified: true,
  twoFactorEnabled: false,
};

// ===== API 模拟服务 =====

// 模拟延迟
const mockDelay = (ms: number = 500) => new Promise(resolve => setTimeout(resolve, ms));

// 钱包 API
export const mockWalletApi = {
  getWallets: async () => {
    await mockDelay();
    return { items: MOCK_WALLETS, total: MOCK_WALLETS.length };
  },
  getTransactions: async () => {
    await mockDelay();
    return { items: MOCK_TRANSACTIONS, total: MOCK_TRANSACTIONS.length };
  },
};

// 知识库 API
export const mockKnowledgeApi = {
  getKnowledgeBases: async () => {
    await mockDelay();
    return { items: MOCK_KNOWLEDGE_BASES, total: MOCK_KNOWLEDGE_BASES.length };
  },
  getDocuments: async () => {
    await mockDelay();
    return { items: MOCK_KNOWLEDGE_DOCUMENTS, total: MOCK_KNOWLEDGE_DOCUMENTS.length };
  },
};

// 人才市场 API
export const mockTalentApi = {
  getJobs: async () => {
    await mockDelay();
    return { items: MOCK_JOBS, total: MOCK_JOBS.length };
  },
  getTalents: async () => {
    await mockDelay();
    return { items: MOCK_TALENTS, total: MOCK_TALENTS.length };
  },
  getMarketStats: async () => {
    await mockDelay();
    return {
      activeTalents: 1289,
      openJobs: 456,
      successRate: 87
    };
  },
};

// 组织 API
export const mockOrganizationApi = {
  getOrganizations: async () => {
    await mockDelay();
    return { items: MOCK_ORGANIZATIONS, total: MOCK_ORGANIZATIONS.length };
  },
};

// Launchpad API
export const mockLaunchpadApi = {
  getProjects: async () => {
    await mockDelay();
    return { items: MOCK_LAUNCHPAD_PROJECTS, total: MOCK_LAUNCHPAD_PROJECTS.length };
  },
};

// Token Economy API
export const mockTokenApi = {
  getEconomy: async () => {
    await mockDelay();
    return MOCK_TOKEN_ECONOMY;
  },
};

// User API
export const mockUserApi = {
  getProfile: async () => {
    await mockDelay();
    return MOCK_USER_PROFILE;
  },
};

export default {
  wallets: MOCK_WALLETS,
  transactions: MOCK_TRANSACTIONS,
  knowledgeBases: MOCK_KNOWLEDGE_BASES,
  knowledgeDocuments: MOCK_KNOWLEDGE_DOCUMENTS,
  jobs: MOCK_JOBS,
  talents: MOCK_TALENTS,
  organizations: MOCK_ORGANIZATIONS,
  runTrends: MOCK_RUN_TRENDS,
  launchpadProjects: MOCK_LAUNCHPAD_PROJECTS,
  tokenEconomy: MOCK_TOKEN_ECONOMY,
  userProfile: MOCK_USER_PROFILE,
  api: {
    wallet: mockWalletApi,
    knowledge: mockKnowledgeApi,
    talent: mockTalentApi,
    organization: mockOrganizationApi,
    launchpad: mockLaunchpadApi,
    token: mockTokenApi,
    user: mockUserApi,
  },
};
