export interface AIAgent {
  id: string;
  name: string;
  description: string;
  capabilities: string[];
  status: 'active' | 'inactive' | 'compiling' | 'deploying' | 'error';
  version: string;
  createdAt: string;
  updatedAt: string;
  deployedAt?: string;
  lastRunAt?: string;
  runCount: number;
  successRate: number;
  code?: string;
  logs?: AgentLog[];
  metrics?: AgentMetrics;
}

export interface AgentLog {
  id: string;
  timestamp: string;
  level: 'info' | 'warning' | 'error' | 'success';
  message: string;
  metadata?: Record<string, any>;
}

export interface AgentMetrics {
  cpuUsage: number;
  memoryUsage: number;
  responseTime: number;
  requestsPerMinute: number;
  errorsPerHour: number;
}

export interface CompileResult {
  success: boolean;
  output: string;
  errors: CompileError[];
  warnings: CompileWarning[];
  duration: number;
}

export interface CompileError {
  line: number;
  column: number;
  message: string;
  code: string;
}

export interface CompileWarning {
  line: number;
  column: number;
  message: string;
}

export interface CreateAgentInput {
  name: string;
  description: string;
  capabilities: string[];
  code?: string;
}

export interface UpdateAgentInput {
  name?: string;
  description?: string;
  capabilities?: string[];
  code?: string;
}

export type AgentCapability =
  | '自然语言处理'
  | '图像识别'
  | '数据分析'
  | '代码生成'
  | '智能对话'
  | '任务调度'
  | 'API集成'
  | '文档处理'
  | '语音识别'
  | '推荐系统';

export const AGENT_CAPABILITIES: AgentCapability[] = [
  '自然语言处理',
  '图像识别',
  '数据分析',
  '代码生成',
  '智能对话',
  '任务调度',
  'API集成',
  '文档处理',
  '语音识别',
  '推荐系统',
];

export const AGENT_TEMPLATES = {
  python: `class AIAgent:
    """
    AI Agent 基础模板
    实现核心功能接口
    """

    def __init__(self, config):
        self.config = config
        self.name = config.get('name', 'Unnamed Agent')
        self.version = config.get('version', '1.0.0')

    async def initialize(self):
        """初始化代理"""
        pass

    async def process(self, input_data):
        """处理输入数据"""
        # TODO: 实现核心逻辑
        return {
            'status': 'success',
            'output': None
        }

    async def cleanup(self):
        """清理资源"""
        pass`,

  typescript: `import { BaseAgent, AgentConfig } from '@gaas/agent-sdk';

/**
 * AI Agent 基础模板
 * 实现核心功能接口
 */
export class AIAgent extends BaseAgent {
  constructor(config: AgentConfig) {
    super(config);
  }

  async initialize(): Promise<void> {
    // 初始化代理
  }

  async process(input: unknown): Promise<AgentOutput> {
    // TODO: 实现核心逻辑
    return {
      status: 'success',
      output: null
    };
  }

  async cleanup(): Promise<void> {
    // 清理资源
  }
}

interface AgentOutput {
  status: 'success' | 'error';
  output: unknown;
}`,

  go: `package agent

import (
    "context"
    "fmt"
)

// AIAgent 基础代理结构
type AIAgent struct {
    Name    string
    Version string
    Config  map[string]interface{}
}

// NewAIAgent 创建代理实例
func NewAIAgent(config map[string]interface{}) *AIAgent {
    return &AIAgent{
        Name:    config["name"].(string),
        Version: config["version"].(string),
        Config:  config,
    }
}

// Initialize 初始化代理
func (a *AIAgent) Initialize(ctx context.Context) error {
    // TODO: 实现初始化逻辑
    return nil
}

// Process 处理输入数据
func (a *AIAgent) Process(ctx context.Context, input interface{}) (interface{}, error) {
    // TODO: 实现核心逻辑
    return nil, nil
}

// Cleanup 清理资源
func (a *AIAgent) Cleanup(ctx context.Context) error {
    return nil
}`,
};

export const DEFAULT_AGENT_CODE = AGENT_TEMPLATES.typescript;
