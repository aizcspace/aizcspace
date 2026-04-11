/**
 * Agent Market Mock Data - Agent市场模拟数据
 */

import type { MarketAgent, UserAgent, AgentReview } from '../types';

// 模拟市场Agent数据
export const mockMarketAgents: MarketAgent[] = [
  {
    id: 'agent-001',
    name: '智能代码审查助手',
    description: '基于AI的代码审查助手，支持多种编程语言。可以自动检测代码中的潜在问题、安全漏洞、性能瓶颈，并提供优化建议。支持GitHub、GitLab等主流代码仓库集成。',
    shortDescription: 'AI驱动的代码审查助手，支持多语言和主流代码仓库',
    icon: 'Code2',
    coverImage: '/images/agents/code-review.jpg',

    publisherId: 'user-001',
    publisherName: 'CodeMaster AI',
    publisherAvatar: '/avatars/codemaster.png',
    workbenchType: 'dev',
    publishStatus: 'published',

    version: '2.1.0',
    currentVersionId: 'ver-003',
    versions: [
      {
        id: 'ver-001',
        version: '1.0.0',
        changelog: '初始版本发布',
        components: [],
        status: 'deprecated',
        createdAt: '2026-01-15T00:00:00Z',
        publishedAt: '2026-01-20T00:00:00Z'
      },
      {
        id: 'ver-002',
        version: '2.0.0',
        changelog: '新增安全漏洞检测功能',
        components: [],
        status: 'deprecated',
        createdAt: '2026-02-10T00:00:00Z',
        publishedAt: '2026-02-15T00:00:00Z'
      },
      {
        id: 'ver-003',
        version: '2.1.0',
        changelog: '优化性能分析算法，支持Go语言',
        components: [],
        status: 'published',
        createdAt: '2026-03-20T00:00:00Z',
        publishedAt: '2026-03-25T00:00:00Z'
      }
    ],

    components: [
      {
        id: 'tool-001',
        type: 'tool',
        name: '代码分析器',
        description: '静态代码分析工具',
        version: '3.2.1',
        config: { languages: ['typescript', 'python', 'go', 'rust'] }
      },
      {
        id: 'skill-001',
        type: 'skill',
        name: '代码审查技能',
        description: 'AI代码审查核心技能',
        version: '2.0.0'
      },
      {
        id: 'mcp-001',
        type: 'mcp',
        name: 'GitHub MCP',
        description: 'GitHub集成服务',
        version: '2.1.0'
      }
    ],

    demo: {
      enabled: true,
      demoInputs: [
        {
          id: 'code',
          label: '代码片段',
          placeholder: '粘贴您的代码...',
          value: '',
          type: 'textarea'
        },
        {
          id: 'language',
          label: '编程语言',
          placeholder: '选择语言',
          value: 'typescript',
          type: 'select',
          options: [
            { label: 'TypeScript', value: 'typescript' },
            { label: 'Python', value: 'python' },
            { label: 'Go', value: 'go' },
            { label: 'Rust', value: 'rust' }
          ]
        }
      ],
      demoVideoUrl: '/videos/code-review-demo.mp4',
      demoScreenshots: ['/images/demo/code-1.jpg', '/images/demo/code-2.jpg'],
      description: '输入代码片段，AI将自动分析并提供改进建议'
    },

    pricing: {
      type: 'subscription',
      price: 50,
      currency: 'AIZC',
      subscriptionPeriod: 'monthly',
      trialDays: 7
    },

    k8sService: {
      serviceName: 'code-review-agent-001',
      namespace: 'agent-market',
      podId: 'pod-code-001',
      endpoint: 'https://agent-001.gaas-platform.com',
      port: 8080,
      status: 'running',
      createdAt: '2026-03-25T00:00:00Z',
      lastHealthCheck: '2026-03-28T10:00:00Z',
      replicas: 2,
      resources: {
        cpu: '500m',
        memory: '1Gi',
        gpu: 'nvidia-t4'
      }
    },

    stats: {
      totalSales: 1250,
      totalRevenue: 62500,
      activeUsers: 890,
      totalExecutions: 125000,
      avgResponseTime: 2.3,
      successRate: 98.5
    },

    reviews: [
      {
        id: 'review-001',
        userId: 'user-123',
        userName: '张三',
        userAvatar: '/avatars/user1.png',
        rating: 5,
        comment: '非常实用的工具，帮我发现了很多潜在的bug！',
        createdAt: '2026-03-20T00:00:00Z',
        helpful: 45
      },
      {
        id: 'review-002',
        userId: 'user-456',
        userName: '李四',
        userAvatar: '/avatars/user2.png',
        rating: 4,
        comment: '整体不错，但是Go语言的支持还可以再完善一些',
        createdAt: '2026-03-22T00:00:00Z',
        helpful: 23
      }
    ],
    rating: 4.8,

    createdAt: '2026-01-15T00:00:00Z',
    updatedAt: '2026-03-25T00:00:00Z',
    publishedAt: '2026-01-20T00:00:00Z',

    tags: ['代码审查', '开发工具', 'AI助手', '自动化'],
    category: 'development'
  },

  {
    id: 'agent-002',
    name: '量化交易策略助手',
    description: '专业的量化交易策略开发和回测助手。支持多种策略模板，自动回测优化，风险评估。集成主流交易所API，支持实时交易执行。',
    shortDescription: '量化交易策略开发和回测AI助手',
    icon: 'TrendingUp',
    coverImage: '/images/agents/quant-trading.jpg',

    publisherId: 'user-002',
    publisherName: 'QuantMaster',
    publisherAvatar: '/avatars/quantmaster.png',
    workbenchType: 'financial',
    publishStatus: 'published',

    version: '1.5.0',
    currentVersionId: 'ver-005',
    versions: [],

    components: [
      {
        id: 'tool-002',
        type: 'tool',
        name: '回测引擎',
        description: '历史数据回测工具',
        version: '2.0.0'
      },
      {
        id: 'skill-002',
        type: 'skill',
        name: '策略分析',
        description: '策略性能分析技能',
        version: '1.2.0'
      }
    ],

    demo: {
      enabled: true,
      demoInputs: [
        {
          id: 'symbol',
          label: '交易对',
          placeholder: '例如: BTC/USDT',
          value: 'BTC/USDT',
          type: 'text'
        }
      ],
      demoScreenshots: ['/images/demo/quant-1.jpg'],
      description: '输入交易对，AI将分析历史数据并提供策略建议'
    },

    pricing: {
      type: 'pay_per_use',
      price: 5,
      currency: 'AIZC',
      usageLimit: 100
    },

    stats: {
      totalSales: 890,
      totalRevenue: 4450,
      activeUsers: 456,
      totalExecutions: 89000,
      avgResponseTime: 5.2,
      successRate: 96.8
    },

    reviews: [],
    rating: 4.6,

    createdAt: '2026-02-01T00:00:00Z',
    updatedAt: '2026-03-20T00:00:00Z',
    publishedAt: '2026-02-05T00:00:00Z',

    tags: ['量化交易', '金融', '策略', '回测'],
    category: 'finance'
  },

  {
    id: 'agent-003',
    name: '短视频脚本生成器',
    description: 'AI驱动的短视频脚本生成工具。支持抖音、TikTok、YouTube Shorts等平台。自动生成创意脚本、分镜、配音稿。',
    shortDescription: 'AI短视频脚本生成工具，支持多平台',
    icon: 'Video',
    coverImage: '/images/agents/video-script.jpg',

    publisherId: 'user-003',
    publisherName: 'VideoAI Studio',
    publisherAvatar: '/avatars/videoai.png',
    workbenchType: 'video',
    publishStatus: 'published',

    version: '3.0.0',
    currentVersionId: 'ver-008',
    versions: [],

    components: [
      {
        id: 'skill-003',
        type: 'skill',
        name: '创意生成',
        description: '创意脚本生成技能',
        version: '3.0.0'
      },
      {
        id: 'tool-003',
        type: 'tool',
        name: '分镜工具',
        description: '自动分镜生成',
        version: '2.1.0'
      }
    ],

    demo: {
      enabled: true,
      demoInputs: [
        {
          id: 'topic',
          label: '视频主题',
          placeholder: '例如: AI产品介绍',
          value: '',
          type: 'text'
        },
        {
          id: 'platform',
          label: '目标平台',
          placeholder: '选择平台',
          value: 'douyin',
          type: 'select',
          options: [
            { label: '抖音', value: 'douyin' },
            { label: 'TikTok', value: 'tiktok' },
            { label: 'YouTube Shorts', value: 'youtube' }
          ]
        }
      ],
      demoScreenshots: ['/images/demo/video-1.jpg', '/images/demo/video-2.jpg'],
      description: '输入视频主题，AI将生成完整的脚本和分镜'
    },

    pricing: {
      type: 'one_time',
      price: 200,
      currency: 'AIZC'
    },

    stats: {
      totalSales: 2100,
      totalRevenue: 420000,
      activeUsers: 1800,
      totalExecutions: 45000,
      avgResponseTime: 3.1,
      successRate: 99.2
    },

    reviews: [],
    rating: 4.9,

    createdAt: '2026-01-20T00:00:00Z',
    updatedAt: '2026-03-22T00:00:00Z',
    publishedAt: '2026-01-25T00:00:00Z',

    tags: ['视频创作', '脚本生成', '内容创作', 'AI工具'],
    category: 'content'
  },

  {
    id: 'agent-004',
    name: '电商智能客服',
    description: '7x24小时智能客服助手。自动回复常见问题，处理订单查询、退换货申请。支持多语言，情感分析，智能转人工。',
    shortDescription: '7x24小时电商智能客服助手',
    icon: 'MessageCircle',
    coverImage: '/images/agents/ecommerce-cs.jpg',

    publisherId: 'user-004',
    publisherName: 'EcommerceAI',
    publisherAvatar: '/avatars/ecommerceai.png',
    workbenchType: 'ecommerce',
    publishStatus: 'published',

    version: '2.5.0',
    currentVersionId: 'ver-010',
    versions: [],

    components: [
      {
        id: 'skill-004',
        type: 'skill',
        name: '客服对话',
        description: '智能客服对话技能',
        version: '2.5.0'
      },
      {
        id: 'mcp-002',
        type: 'mcp',
        name: '订单系统MCP',
        description: '订单查询服务',
        version: '1.8.0'
      }
    ],

    demo: {
      enabled: true,
      demoInputs: [
        {
          id: 'question',
          label: '客户问题',
          placeholder: '例如: 我的订单什么时候发货？',
          value: '我的订单什么时候发货？',
          type: 'text'
        }
      ],
      demoScreenshots: ['/images/demo/cs-1.jpg'],
      description: '输入客户问题，AI将生成专业的客服回复'
    },

    pricing: {
      type: 'subscription',
      price: 100,
      currency: 'AIZC',
      subscriptionPeriod: 'monthly',
      trialDays: 14
    },

    stats: {
      totalSales: 560,
      totalRevenue: 56000,
      activeUsers: 420,
      totalExecutions: 560000,
      avgResponseTime: 1.2,
      successRate: 97.5
    },

    reviews: [],
    rating: 4.7,

    createdAt: '2026-02-10T00:00:00Z',
    updatedAt: '2026-03-24T00:00:00Z',
    publishedAt: '2026-02-15T00:00:00Z',

    tags: ['客服', '电商', '自动化', '对话AI'],
    category: 'customer_service'
  },

  {
    id: 'agent-005',
    name: '营销文案生成器',
    description: '专业的营销文案生成工具。支持多种营销场景：社交媒体、邮件营销、广告文案、产品描述。AI学习您的品牌调性，生成一致风格的内容。',
    shortDescription: '专业营销文案生成工具，支持多场景',
    icon: 'PenTool',
    coverImage: '/images/agents/marketing-copy.jpg',

    publisherId: 'user-005',
    publisherName: 'MarketingPro AI',
    publisherAvatar: '/avatars/marketingpro.png',
    workbenchType: 'marketing',
    publishStatus: 'published',

    version: '1.8.0',
    currentVersionId: 'ver-012',
    versions: [],

    components: [
      {
        id: 'skill-005',
        type: 'skill',
        name: '文案创作',
        description: '营销文案创作技能',
        version: '1.8.0'
      }
    ],

    demo: {
      enabled: true,
      demoInputs: [
        {
          id: 'product',
          label: '产品名称',
          placeholder: '例如: AI智能手表',
          value: '',
          type: 'text'
        },
        {
          id: 'scene',
          label: '使用场景',
          placeholder: '选择场景',
          value: 'social',
          type: 'select',
          options: [
            { label: '社交媒体', value: 'social' },
            { label: '邮件营销', value: 'email' },
            { label: '广告文案', value: 'ad' },
            { label: '产品描述', value: 'product' }
          ]
        }
      ],
      demoScreenshots: ['/images/demo/marketing-1.jpg'],
      description: '输入产品信息，AI将生成专业的营销文案'
    },

    pricing: {
      type: 'free',
      price: 0,
      currency: 'AIZC'
    },

    stats: {
      totalSales: 3200,
      totalRevenue: 0,
      activeUsers: 2800,
      totalExecutions: 125000,
      avgResponseTime: 2.8,
      successRate: 98.9
    },

    reviews: [],
    rating: 4.5,

    createdAt: '2026-03-01T00:00:00Z',
    updatedAt: '2026-03-26T00:00:00Z',
    publishedAt: '2026-03-05T00:00:00Z',

    tags: ['营销', '文案', '内容创作', '免费'],
    category: 'marketing'
  }
];

// 模拟用户已购买的Agent
export const mockUserAgents: UserAgent[] = [
  {
    id: 'user-agent-001',
    marketAgentId: 'agent-001',
    name: '智能代码审查助手',
    description: '基于AI的代码审查助手',
    icon: 'Code2',

    purchasePrice: 50,
    purchaseDate: '2026-03-20T00:00:00Z',
    usageCount: 125,

    runtimeStatus: 'running',
    k8sService: {
      serviceName: 'user-code-review-001',
      namespace: 'user-agents',
      podId: 'pod-user-001',
      endpoint: 'https://user-001.gaas-platform.com',
      port: 8080,
      status: 'running',
      createdAt: '2026-03-20T00:00:00Z',
      lastHealthCheck: '2026-03-28T10:00:00Z',
      replicas: 1,
      resources: {
        cpu: '250m',
        memory: '512Mi'
      }
    },

    customConfig: {
      languages: ['typescript', 'python'],
      strictMode: true
    },

    createdAt: '2026-03-20T00:00:00Z',
    updatedAt: '2026-03-28T00:00:00Z',
    lastUsedAt: '2026-03-28T09:30:00Z'
  },

  {
    id: 'user-agent-002',
    marketAgentId: 'agent-003',
    name: '短视频脚本生成器',
    description: 'AI驱动的短视频脚本生成工具',
    icon: 'Video',

    purchasePrice: 200,
    purchaseDate: '2026-03-22T00:00:00Z',
    usageCount: 15,

    runtimeStatus: 'stopped',

    customConfig: {
      defaultPlatform: 'douyin',
      style: 'professional'
    },

    createdAt: '2026-03-22T00:00:00Z',
    updatedAt: '2026-03-25T00:00:00Z',
    lastUsedAt: '2026-03-25T14:20:00Z'
  }
];

// 模拟评价数据
export const mockReviews: AgentReview[] = [
  {
    id: 'review-001',
    userId: 'user-123',
    userName: '张三',
    userAvatar: '/avatars/user1.png',
    rating: 5,
    comment: '非常实用的工具，帮我发现了很多潜在的bug！强烈推荐给大家。',
    createdAt: '2026-03-20T00:00:00Z',
    helpful: 45
  },
  {
    id: 'review-002',
    userId: 'user-456',
    userName: '李四',
    userAvatar: '/avatars/user2.png',
    rating: 4,
    comment: '整体不错，但是Go语言的支持还可以再完善一些。希望后续版本能改进。',
    createdAt: '2026-03-22T00:00:00Z',
    helpful: 23
  },
  {
    id: 'review-003',
    userId: 'user-789',
    userName: '王五',
    userAvatar: '/avatars/user3.png',
    rating: 5,
    comment: '性价比很高，订阅制很合理。团队每天都在用。',
    createdAt: '2026-03-24T00:00:00Z',
    helpful: 18
  }
];

// 获取热门Agent
export const getTrendingAgents = () => {
  return mockMarketAgents
    .filter(agent => agent.publishStatus === 'published')
    .sort((a, b) => b.stats.totalSales - a.stats.totalSales)
    .slice(0, 6);
};

// 获取推荐Agent
export const getRecommendedAgents = () => {
  return mockMarketAgents
    .filter(agent => agent.publishStatus === 'published')
    .sort((a, b) => b.rating - a.rating)
    .slice(0, 6);
};

// 按工作台筛选
export const getAgentsByWorkbench = (workbenchType: string) => {
  return mockMarketAgents.filter(
    agent => agent.workbenchType === workbenchType && agent.publishStatus === 'published'
  );
};

// 按分类筛选
export const getAgentsByCategory = (category: string) => {
  return mockMarketAgents.filter(
    agent => agent.category === category && agent.publishStatus === 'published'
  );
};

// 搜索Agent
export const searchAgents = (query: string) => {
  const lowerQuery = query.toLowerCase();
  return mockMarketAgents.filter(
    agent =>
      agent.publishStatus === 'published' &&
      (agent.name.toLowerCase().includes(lowerQuery) ||
        agent.description.toLowerCase().includes(lowerQuery) ||
        agent.tags.some(tag => tag.toLowerCase().includes(lowerQuery)))
  );
};
