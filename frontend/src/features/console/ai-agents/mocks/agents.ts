import type { AIAgent, AgentLog, CompileResult, AgentMetrics } from '../types';

export { AGENT_CAPABILITIES } from '../types';

export const mockAgents: AIAgent[] = [
  {
    id: 'agent-001',
    name: '智能客服助手',
    description: '基于自然语言处理的智能客服代理，支持多轮对话和意图识别',
    capabilities: ['自然语言处理', '智能对话', '任务调度'],
    status: 'active',
    version: '2.1.0',
    createdAt: '2026-01-15T08:00:00Z',
    updatedAt: '2026-03-20T15:30:00Z',
    deployedAt: '2026-03-20T15:30:00Z',
    lastRunAt: '2026-03-22T10:15:00Z',
    runCount: 15234,
    successRate: 98.5,
    code: `import { BaseAgent } from '@gaas/agent-sdk';

export class CustomerServiceAgent extends BaseAgent {
  async process(input: string) {
    const intent = await this.classifyIntent(input);
    return await this.handleIntent(intent, input);
  }

  private async classifyIntent(text: string) {
    // 意图分类逻辑
    return 'general_inquiry';
  }

  private async handleIntent(intent: string, text: string) {
    // 处理逻辑
    return { response: '您好，有什么可以帮助您的吗？' };
  }
}`,
    metrics: {
      cpuUsage: 15.2,
      memoryUsage: 256,
      responseTime: 245,
      requestsPerMinute: 120,
      errorsPerHour: 2,
    },
  },
  {
    id: 'agent-002',
    name: '数据分析专家',
    description: '自动化数据分析代理，支持多种数据源接入和智能报表生成',
    capabilities: ['数据分析', 'API集成', '文档处理'],
    status: 'active',
    version: '1.5.3',
    createdAt: '2026-02-01T10:00:00Z',
    updatedAt: '2026-03-18T09:00:00Z',
    deployedAt: '2026-02-10T14:00:00Z',
    lastRunAt: '2026-03-22T09:45:00Z',
    runCount: 8765,
    successRate: 96.8,
    metrics: {
      cpuUsage: 32.5,
      memoryUsage: 512,
      responseTime: 1200,
      requestsPerMinute: 45,
      errorsPerHour: 5,
    },
  },
  {
    id: 'agent-003',
    name: '代码生成器',
    description: '智能代码生成代理，支持多种编程语言和框架',
    capabilities: ['代码生成', '自然语言处理', '文档处理'],
    status: 'inactive',
    version: '1.0.0',
    createdAt: '2026-03-01T12:00:00Z',
    updatedAt: '2026-03-15T16:00:00Z',
    runCount: 1234,
    successRate: 92.3,
  },
  {
    id: 'agent-004',
    name: '图像识别助手',
    description: '基于深度学习的图像识别代理，支持物体检测和图像分类',
    capabilities: ['图像识别', '数据分析', 'API集成'],
    status: 'active',
    version: '3.0.1',
    createdAt: '2025-12-10T09:00:00Z',
    updatedAt: '2026-03-21T11:00:00Z',
    deployedAt: '2026-01-20T10:00:00Z',
    lastRunAt: '2026-03-22T10:30:00Z',
    runCount: 28900,
    successRate: 99.1,
    metrics: {
      cpuUsage: 45.8,
      memoryUsage: 1024,
      responseTime: 800,
      requestsPerMinute: 60,
      errorsPerHour: 1,
    },
  },
  {
    id: 'agent-005',
    name: '语音助手',
    description: '语音识别与合成代理，支持多语言语音交互',
    capabilities: ['语音识别', '自然语言处理', '智能对话'],
    status: 'compiling',
    version: '0.9.0',
    createdAt: '2026-03-20T14:00:00Z',
    updatedAt: '2026-03-22T10:00:00Z',
    runCount: 0,
    successRate: 0,
  },
  {
    id: 'agent-006',
    name: '推荐引擎',
    description: '个性化推荐系统代理，基于用户行为进行智能推荐',
    capabilities: ['推荐系统', '数据分析', '机器学习'],
    status: 'deploying',
    version: '2.0.0',
    createdAt: '2026-03-10T08:00:00Z',
    updatedAt: '2026-03-22T10:00:00Z',
    runCount: 5678,
    successRate: 94.7,
  },
  {
    id: 'agent-007',
    name: '文档处理助手',
    description: '智能文档处理代理，支持文档解析、摘要生成和格式转换',
    capabilities: ['文档处理', '自然语言处理', 'API集成'],
    status: 'error',
    version: '1.2.0',
    createdAt: '2026-02-20T11:00:00Z',
    updatedAt: '2026-03-22T09:00:00Z',
    deployedAt: '2026-02-25T15:00:00Z',
    lastRunAt: '2026-03-22T08:00:00Z',
    runCount: 3456,
    successRate: 85.2,
    metrics: {
      cpuUsage: 8.5,
      memoryUsage: 128,
      responseTime: 500,
      requestsPerMinute: 30,
      errorsPerHour: 45,
    },
  },
  {
    id: 'agent-008',
    name: 'API集成器',
    description: '通用API集成代理，支持多种第三方服务的快速接入',
    capabilities: ['API集成', '任务调度', '数据处理'],
    status: 'active',
    version: '1.8.0',
    createdAt: '2026-01-25T13:00:00Z',
    updatedAt: '2026-03-19T17:00:00Z',
    deployedAt: '2026-02-05T09:00:00Z',
    lastRunAt: '2026-03-22T10:20:00Z',
    runCount: 12345,
    successRate: 97.5,
    metrics: {
      cpuUsage: 12.3,
      memoryUsage: 192,
      responseTime: 350,
      requestsPerMinute: 200,
      errorsPerHour: 3,
    },
  },
];

export const mockAgentLogs: Record<string, AgentLog[]> = {
  'agent-001': [
    { id: 'log-001', timestamp: '2026-03-22T10:15:00Z', level: 'info', message: 'Agent started processing request', metadata: { requestId: 'req-001' } },
    { id: 'log-002', timestamp: '2026-03-22T10:14:55Z', level: 'success', message: 'Successfully handled customer inquiry', metadata: { duration: 245 } },
    { id: 'log-003', timestamp: '2026-03-22T10:14:30Z', level: 'info', message: 'Intent classified: general_inquiry' },
    { id: 'log-004', timestamp: '2026-03-22T10:14:00Z', level: 'warning', message: 'High latency detected in NLP service' },
    { id: 'log-005', timestamp: '2026-03-22T10:13:00Z', level: 'info', message: 'Agent initialized successfully' },
  ],
  'agent-002': [
    { id: 'log-101', timestamp: '2026-03-22T09:45:00Z', level: 'info', message: 'Data analysis job completed', metadata: { records: 5000 } },
    { id: 'log-102', timestamp: '2026-03-22T09:40:00Z', level: 'info', message: 'Connected to database: analytics_db' },
    { id: 'log-103', timestamp: '2026-03-22T09:30:00Z', level: 'success', message: 'Report generated: monthly_sales' },
  ],
  'agent-007': [
    { id: 'log-701', timestamp: '2026-03-22T09:00:00Z', level: 'error', message: 'Connection timeout to document service', metadata: { retry: 3 } },
    { id: 'log-702', timestamp: '2026-03-22T08:59:00Z', level: 'error', message: 'Failed to parse PDF document', metadata: { error: 'Invalid format' } },
    { id: 'log-703', timestamp: '2026-03-22T08:55:00Z', level: 'warning', message: 'Memory usage exceeded threshold' },
  ],
};

export const mockCompileResults: Record<string, CompileResult> = {
  'agent-001': {
    success: true,
    output: 'Build completed successfully!\\nOutput: dist/agent-001.js\\nSize: 245 KB\\nBuild time: 3.2s',
    errors: [],
    warnings: [
      { line: 15, column: 8, message: 'Unused import: BaseAgent' },
    ],
    duration: 3200,
  },
  'agent-005': {
    success: false,
    output: 'Build failed with errors',
    errors: [
      { line: 24, column: 12, message: "Property 'recognize' does not exist on type 'SpeechEngine'", code: 'TS2339' },
      { line: 45, column: 5, message: "Cannot find module '@gaas/speech-sdk'", code: 'TS2307' },
    ],
    warnings: [
      { line: 10, column: 3, message: 'Variable is declared but never used' },
    ],
    duration: 1500,
  },
};

export const mockMetricsHistory: AgentMetrics[] = [
  { cpuUsage: 12, memoryUsage: 240, responseTime: 230, requestsPerMinute: 110, errorsPerHour: 1 },
  { cpuUsage: 15, memoryUsage: 245, responseTime: 235, requestsPerMinute: 115, errorsPerHour: 2 },
  { cpuUsage: 14, memoryUsage: 250, responseTime: 240, requestsPerMinute: 118, errorsPerHour: 2 },
  { cpuUsage: 16, memoryUsage: 252, responseTime: 245, requestsPerMinute: 120, errorsPerHour: 2 },
  { cpuUsage: 15, memoryUsage: 256, responseTime: 245, requestsPerMinute: 120, errorsPerHour: 2 },
];
