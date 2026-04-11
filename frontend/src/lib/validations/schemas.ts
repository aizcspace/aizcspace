import { z } from 'zod';
import {
  titleSchema,
  descriptionSchema,
  shortDescriptionSchema,
  repoNameSchema,
  urlSchema,
  ethereumAddressSchema,
  amountSchema,
  percentageSchema,
  tagsSchema,
  optionalTagsSchema,
  futureDateSchema,
  imageFileSchema,
  documentFileSchema,
} from './common';

/**
 * 业务场景验证 Schema
 */

// ============ 项目相关 ============

// 创建项目验证
export const createProjectSchema = z.object({
  name: titleSchema,
  repoName: repoNameSchema,
  description: descriptionSchema,
  visibility: z.enum(['public', 'private'], {
    message: '请选择项目可见性',
  }),
  namespace: z.string().min(1, '请选择命名空间'),
  tags: optionalTagsSchema,
  stakeAmount: amountSchema.optional(),
});

export type CreateProjectInput = z.infer<typeof createProjectSchema>;

// ============ 工作流相关 ============

// 创建/编辑工作流验证
export const workflowSchema = z.object({
  name: titleSchema,
  description: shortDescriptionSchema,
  category: z.string().min(1, '请选择分类'),
  tags: optionalTagsSchema,
  isPublic: z.boolean().default(false),
  dsl: z.string().min(1, '工作流配置不能为空'),
});

export type WorkflowInput = z.infer<typeof workflowSchema>;

// 发布工作流到市场
export const publishWorkflowSchema = workflowSchema.extend({
  price: amountSchema.optional(),
  requiresApproval: z.boolean().default(false),
  thumbnail: imageFileSchema.optional(),
});

export type PublishWorkflowInput = z.infer<typeof publishWorkflowSchema>;

// ============ API 市场相关 ============

// 发布 API 验证
export const publishApiSchema = z.object({
  name: titleSchema,
  description: descriptionSchema,
  category: z.string().min(1, '请选择API分类'),
  tags: tagsSchema,
  endpoint: urlSchema,
  method: z.enum(['GET', 'POST', 'PUT', 'DELETE', 'PATCH'], {
    message: '请选择HTTP方法',
  }),
  pricing: z.object({
    model: z.enum(['free', 'per_request', 'subscription'], {
      message: '请选择计费模式',
    }),
    price: amountSchema.optional(),
  }),
  authentication: z.object({
    type: z.enum(['none', 'api_key', 'oauth', 'jwt']),
    required: z.boolean(),
  }),
  rateLimit: z.object({
    enabled: z.boolean(),
    requestsPerMinute: z.number().positive().optional(),
  }).optional(),
  documentation: z.string().min(50, 'API文档至少需要50个字符'),
});

export type PublishApiInput = z.infer<typeof publishApiSchema>;

// ============ MCP 服务器相关 ============

// 发布 MCP 服务器验证
export const publishMcpSchema = z.object({
  name: titleSchema,
  description: descriptionSchema,
  command: z.string().min(1, '启动命令不能为空'),
  args: z.array(z.string()).optional(),
  env: z.record(z.string(), z.string()).optional(),
  categories: z.array(z.string()).min(1, '至少选择一个分类'),
  icon: z.string().url('请输入有效的图标URL').optional(),
  homepage: urlSchema.optional(),
  repository: urlSchema.optional(),
  readme: z.string().min(100, 'README至少需要100个字符'),
});

export type PublishMcpInput = z.infer<typeof publishMcpSchema>;

// ============ 社区相关 ============

// 创建帖子验证
export const createPostSchema = z.object({
  title: titleSchema,
  content: z.string().min(20, '帖子内容至少需要20个字符'),
  category: z.string().min(1, '请选择分类'),
  tags: tagsSchema,
  attachments: z.array(documentFileSchema).max(5, '最多上传5个附件').optional(),
});

export type CreatePostInput = z.infer<typeof createPostSchema>;

// 创建活动验证
export const createEventSchema = z.object({
  title: titleSchema,
  description: descriptionSchema,
  startTime: futureDateSchema,
  endTime: futureDateSchema,
  location: z.string().min(1, '活动地点不能为空'),
  maxParticipants: z.number().positive('参与人数必须大于0').optional(),
  registrationDeadline: futureDateSchema.optional(),
  tags: optionalTagsSchema,
  coverImage: imageFileSchema.optional(),
}).refine(
  (data) => new Date(data.startTime) < new Date(data.endTime),
  { message: '结束时间必须晚于开始时间', path: ['endTime'] }
);

export type CreateEventInput = z.infer<typeof createEventSchema>;

// 创建问题验证
export const createQuestionSchema = z.object({
  title: titleSchema,
  content: z.string().min(30, '问题描述至少需要30个字符'),
  tags: tagsSchema,
  bounty: amountSchema.optional(),
});

export type CreateQuestionInput = z.infer<typeof createQuestionSchema>;

// ============ 投资相关 ============

// Launchpad 基础信息验证
export const launchpadBasicInfoSchema = z.object({
  projectName: titleSchema,
  projectDescription: descriptionSchema,
  website: urlSchema.optional(),
  whitepaper: urlSchema.optional(),
  twitter: z.string().optional(),
  telegram: z.string().optional(),
  discord: z.string().optional(),
  logo: imageFileSchema.optional(),
});

export type LaunchpadBasicInfo = z.infer<typeof launchpadBasicInfoSchema>;

// Launchpad 代币信息验证
export const launchpadTokenInfoSchema = z.object({
  tokenName: z.string().min(1, '代币名称不能为空').max(50),
  tokenSymbol: z.string().min(1, '代币符号不能为空').max(10).toUpperCase(),
  totalSupply: z.number().positive('总供应量必须大于0'),
  initialCirculation: percentageSchema,
  tokenAddress: ethereumAddressSchema.optional(),
});

export type LaunchpadTokenInfo = z.infer<typeof launchpadTokenInfoSchema>;

// Launchpad 发售参数验证
export const launchpadSaleParamsSchema = z.object({
  saleStartTime: futureDateSchema,
  saleEndTime: futureDateSchema,
  tokenPrice: amountSchema,
  softCap: amountSchema,
  hardCap: amountSchema,
  minPurchase: amountSchema,
  maxPurchase: amountSchema,
  vestingEnabled: z.boolean(),
  vestingMonths: z.number().positive().optional(),
  cliffMonths: z.number().nonnegative().optional(),
}).refine(
  (data) => new Date(data.saleStartTime) < new Date(data.saleEndTime),
  { message: '结束时间必须晚于开始时间', path: ['saleEndTime'] }
).refine(
  (data) => data.softCap < data.hardCap,
  { message: '硬顶必须大于软顶', path: ['hardCap'] }
).refine(
  (data) => data.minPurchase < data.maxPurchase,
  { message: '最大购买量必须大于最小购买量', path: ['maxPurchase'] }
);

export type LaunchpadSaleParams = z.infer<typeof launchpadSaleParamsSchema>;

// 用户投资验证
export const userInvestSchema = z.object({
  amount: amountSchema,
  token: z.enum(['AIT', 'AIZC', 'USDT', 'USDC'], {
    message: '请选择支付代币',
  }),
  agreedToTerms: z.literal(true, {
    message: '请阅读并同意投资条款',
  }),
});

export type UserInvestInput = z.infer<typeof userInvestSchema>;

// ============ 知识库相关 ============

// 上传文档验证
export const uploadDocumentSchema = z.object({
  file: documentFileSchema,
  collection: z.string().min(1, '请选择文档集合'),
  tags: optionalTagsSchema,
  description: shortDescriptionSchema.optional(),
});

export type UploadDocumentInput = z.infer<typeof uploadDocumentSchema>;

// 创建知识图谱验证
export const createKnowledgeGraphSchema = z.object({
  name: titleSchema,
  description: shortDescriptionSchema,
  sourceDocuments: z.array(z.string()).min(1, '至少选择一个源文档'),
  extractionConfig: z.object({
    entityTypes: z.array(z.string()).min(1, '至少选择一种实体类型'),
    relationshipTypes: z.array(z.string()).optional(),
  }),
});

export type CreateKnowledgeGraphInput = z.infer<typeof createKnowledgeGraphSchema>;

// ============ 矿工相关 ============

// 矿工注册验证
export const minerRegistrationSchema = z.object({
  address: ethereumAddressSchema,
  modelName: z.string().min(1, '请输入支持的模型名称'),
  priceUSD: amountSchema,
  priceAIT: amountSchema,
  endpointURL: urlSchema,
  stakeAIT: amountSchema,
  contactEmail: z.string().email('请输入有效的邮箱'),
  hardwareSpecs: z.string().min(20, '硬件规格描述至少需要20个字符'),
});

export type MinerRegistrationInput = z.infer<typeof minerRegistrationSchema>;

// 矿工提现验证
export const minerWithdrawSchema = z.object({
  amount: amountSchema,
  token: z.enum(['AIT', 'AIZC'], {
    message: '请选择提现代币',
  }),
  address: ethereumAddressSchema,
});

export type MinerWithdrawInput = z.infer<typeof minerWithdrawSchema>;

// ============ 部署相关 ============

// 应用部署验证
export const deployAppSchema = z.object({
  appName: z.string().min(1, '应用名称不能为空').max(50),
  cluster: z.string().min(1, '请选择集群'),
  namespace: z.string().min(1, '请选择命名空间'),
  image: z.string().min(1, '镜像地址不能为空'),
  replicas: z.number().positive().max(10, '副本数不能超过10'),
  resources: z.object({
    cpu: z.string().regex(/^\d+m?$/, '请输入有效的CPU配置，如：500m'),
    memory: z.string().regex(/^\d+Mi?$/, '请输入有效的内存配置，如：512Mi'),
  }),
  env: z.array(z.object({
    key: z.string().min(1, '环境变量名不能为空'),
    value: z.string(),
  })).optional(),
  ports: z.array(z.object({
    name: z.string().optional(),
    port: z.number().min(1).max(65535),
    protocol: z.enum(['TCP', 'UDP']).default('TCP'),
  })).min(1, '至少配置一个端口'),
});

export type DeployAppInput = z.infer<typeof deployAppSchema>;

// ============ 个人设置相关 ============

// 更新个人资料验证
export const updateProfileSchema = z.object({
  username: z.string().min(3).max(20).optional(),
  bio: z.string().max(500).optional(),
  avatar: imageFileSchema.optional(),
  website: urlSchema.optional(),
  location: z.string().max(100).optional(),
  skills: z.array(z.string()).max(20).optional(),
  socialLinks: z.object({
    github: z.string().optional(),
    twitter: z.string().optional(),
    linkedin: z.string().optional(),
  }).optional(),
});

export type UpdateProfileInput = z.infer<typeof updateProfileSchema>;
