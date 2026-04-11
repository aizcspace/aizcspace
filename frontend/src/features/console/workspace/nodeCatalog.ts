export type NodeCategory = 'AIZC' | 'R2R' | 'OpenHands' | 'Control' | 'Integration' | 'Data' | 'LLM' | 'Observability';

export interface NodeCatalogItem {
  type: string;
  name: string;
  category: NodeCategory;
  icon?: string;
  configSchema?: Record<string, any>;
}

export async function fetchNodeCatalog(): Promise<NodeCatalogItem[]> {
  // TODO: 替换为后端API：/api/workflows/nodes
  return [
    // AIZC - AI Integration Container
    {
      type: 'aizc.mcp.call',
      name: 'AIZC · MCP 调用',
      category: 'AIZC',
      configSchema: {
        serverId: { type: 'string', title: 'MCP Server ID', description: '已安装的MCP服务器ID' },
        toolName: { type: 'string', title: 'Tool Name', description: 'MCP工具名称，如 search_notes' },
        input: { type: 'object', title: 'Input', description: '工具输入参数 (JSON对象)' },
        timeout: { type: 'number', title: 'Timeout (秒)', default: 300 },
      }
    },
    {
      type: 'aizc.skill.execute',
      name: 'AIZC · Skill 执行',
      category: 'AIZC',
      configSchema: {
        skillCode: { type: 'string', title: 'Skill Code', description: '已安装的技能代码标识' },
        input: { type: 'string', title: 'Input', description: '技能输入内容' },
        timeout: { type: 'number', title: 'Timeout (秒)', default: 300 },
      }
    },
    {
      type: 'aizc.llm.chat',
      name: 'AIZC · LLM 对话',
      category: 'AIZC',
      configSchema: {
        model: { type: 'string', title: 'Model', enum: ['auto', 'gpt-4', 'claude-3-sonnet', 'deepseek-v3'], default: 'auto' },
        messages: { type: 'array', title: 'Messages', description: '对话消息列表' },
        temperature: { type: 'number', title: 'Temperature', default: 0.7 },
        maxTokens: { type: 'number', title: 'Max Tokens', default: 2000 },
        timeout: { type: 'number', title: 'Timeout (秒)', default: 300 },
      }
    },

    // R2R
    { type: 'r2r.rag', name: 'R2R · RAG 检索', category: 'R2R' },
    { type: 'r2r.research', name: 'R2R · 研究代理', category: 'R2R' },
    { type: 'r2r.ingest', name: 'R2R · 摄取', category: 'R2R' },
    { type: 'r2r.index', name: 'R2R · 索引', category: 'R2R' },
    { type: 'r2r.graph.build', name: 'R2R · 图谱构建', category: 'R2R' },

    // OpenHands
    { type: 'oph.task', name: 'OpenHands · 任务', category: 'OpenHands' },

    // Control
    { type: 'if', name: '条件 If', category: 'Control' },
    { type: 'parallel', name: '并行 Parallel', category: 'Control' },
    { type: 'join', name: '汇聚 Join', category: 'Control' },
    { type: 'foreach', name: '遍历 ForEach', category: 'Control' },
    { type: 'trycatch', name: '异常 Try/Catch', category: 'Control' },

    // Integration
    { type: 'trigger.webhook', name: '触发 · Webhook', category: 'Integration' },
    { type: 'trigger.cron', name: '触发 · Cron', category: 'Integration' },
    { type: 'github.pr', name: 'GitHub · PR事件', category: 'Integration' },
    { type: 'slack.notify', name: 'Slack · 通知', category: 'Integration' },
    { type: 'http.request', name: 'HTTP 请求', category: 'Integration' },

    // Data
    { type: 'data.json.transform', name: 'JSON 变换', category: 'Data' },

    // LLM
    { type: 'llm.embed', name: 'Embedding 计算', category: 'LLM' },

    // Observability
    { type: 'obs.metrics', name: '指标查询', category: 'Observability' },
  ];
}
