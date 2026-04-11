// 投资页面相关类型定义

// 投资项目接口
export interface InvestProject {
  id: string;
  name: string;
  symbol: string;
  description: string;
  logo: string;
  category: string;
  status: 'upcoming' | 'in-progress' | 'ended';
  startDate: string;
  endDate: string;
  targetAmount: number;
  raisedAmount: number;
  minInvestment: number;
  maxInvestment: number;
  price: number;
  totalSupply: number;
  kycRequired: boolean;
  chain: string;
  issuanceMethod: 'public' | 'private' | 'pre-sale' | 'airdrop';
  progress: number;
  investors: number;
  rating: number;
  tags: string[];
  socialLinks: {
    website?: string;
    twitter?: string;
    telegram?: string;
    discord?: string;
    github?: string;
  };
  documents: {
    name: string;
    url: string;
    type: 'whitepaper' | 'roadmap' | 'audit' | 'other';
  }[];
  team: {
    name: string;
    role: string;
    avatar: string;
    linkedin?: string;
    twitter?: string;
  }[];
  milestones: {
    title: string;
    description: string;
    date: string;
    completed: boolean;
  }[];
  risks: string[];
  benefits: string[];
  createdAt: string;
  updatedAt: string;
  // 添加组件期望的字段
  raised?: number;
  hardCap?: number;
  saleType?: string;
  chainId?: string;
  participants?: number;
  startAt?: string;
  endAt?: string;
  brief?: string;
  paymentToken?: string;
  projectId?: string;
}

// 投资筛选条件接口
export interface InvestmentFilters {
  search: string;
  status: string;
  category: string;
  kyc: string;
  chain: string;
  issuanceMethod: string;
  minAmount: number;
  maxAmount: number;
  sortBy: 'newest' | 'oldest' | 'popular' | 'progress' | 'rating';
  viewMode: 'cards' | 'table';
}

// 投资统计接口
export interface InvestmentStats {
  totalProjects: number;
  activeProjects: number;
  totalRaised: number;
  totalInvestors: number;
  averageRating: number;
  successRate: number;
  topCategories: {
    name: string;
    count: number;
    percentage: number;
  }[];
  monthlyStats: {
    month: string;
    projects: number;
    raised: number;
  }[];
}

// 用户投资记录接口
export interface UserInvestment {
  id: string;
  projectId: string;
  project: InvestProject;
  amount: number;
  tokens: number;
  status: 'pending' | 'confirmed' | 'cancelled' | 'refunded';
  investedAt: string;
  confirmedAt?: string;
  transactionHash?: string;
  notes?: string;
}

// 项目详情接口
export interface ProjectDetails extends InvestProject {
  detailedDescription: string;
  technicalSpecs: {
    tokenStandard: string;
    contractAddress?: string;
    decimals: number;
    totalSupply: number;
    circulatingSupply: number;
  };
  roadmap: {
    phase: string;
    title: string;
    description: string;
    startDate: string;
    endDate: string;
    completed: boolean;
  }[];
  partnerships: {
    name: string;
    logo: string;
    description: string;
    website: string;
  }[];
  news: {
    title: string;
    content: string;
    publishedAt: string;
    source: string;
    url: string;
  }[];
}

// 投资表单数据接口
export interface InvestmentFormData {
  projectId: string;
  amount: number;
  paymentMethod: 'crypto' | 'fiat';
  walletAddress: string;
  kycCompleted: boolean;
  termsAccepted: boolean;
  notes?: string;
}

// 广告项目接口
export interface AdItem {
  id: string;
  title: string;
  description?: string;
  cta?: string;
  href?: string;
  background?: string;
  image?: string;
  priority: number;
  active: boolean;
  startDate: string;
  endDate: string;
}

// 项目预览数据接口
export interface ProjectPreview {
  project: InvestProject;
  isFavorite: boolean;
  userInvestment?: UserInvestment;
  canInvest: boolean;
  reason?: string;
}
