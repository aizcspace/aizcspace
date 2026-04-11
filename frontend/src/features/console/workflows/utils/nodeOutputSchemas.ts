/**
 * 节点输出 Schema 注册表
 * 参考 DIFY 设计，为每个节点类型定义输出变量的 Schema
 */

export interface NodeOutputSchema {
  [key: string]: {
    type: 'string' | 'number' | 'boolean' | 'object' | 'array' | 'any'
    description?: string
    required?: boolean
  }
}

/**
 * 节点输出 Schema 注册表
 * 定义所有节点类型的输出变量结构
 */
export const NODE_OUTPUT_SCHEMAS: Record<string, NodeOutputSchema> = {
  // ========== R2R 节点 ==========
  'r2r.rag': {
    result: { type: 'string', description: 'RAG 检索结果', required: true },
    sources: { type: 'array', description: '来源文档列表' },
    citations: { type: 'array', description: '引用信息' },
    metadata: { type: 'object', description: '元数据' },
  },
  'r2r.search': {
    results: { type: 'array', description: '搜索结果', required: true },
    metadata: { type: 'object', description: '元数据' },
    count: { type: 'number', description: '结果数量' },
  },
  'r2r.research': {
    result: { type: 'string', description: '研究结果', required: true },
    sources: { type: 'array', description: '来源链接' },
    citations: { type: 'array', description: '引用信息' },
  },
  'r2r.index': {
    success: { type: 'boolean', description: '索引构建是否成功', required: true },
    count: { type: 'number', description: '索引文档数量' },
    collection: { type: 'string', description: '集合名称' },
  },
  'r2r.ingest': {
    success: { type: 'boolean', description: '摄取是否成功', required: true },
    documentIds: { type: 'array', description: '文档ID列表' },
    count: { type: 'number', description: '摄取文档数量' },
  },
  'r2r.embedding': {
    embeddings: { type: 'array', description: '向量列表', required: true },
    count: { type: 'number', description: '向量数量' },
  },

  // ========== 插件节点 ==========
  // 插件节点的输出 Schema 从插件的 manifest 中获取
  // 这里只定义通用结构
  'plugin.trigger': {
    event: { type: 'object', description: '触发事件数据', required: true },
    timestamp: { type: 'number', description: '触发时间戳' },
  },
  'plugin.tool': {
    result: { type: 'any', description: '工具执行结果', required: true },
    success: { type: 'boolean', description: '执行是否成功' },
  },

  // ========== 外部 API 节点 ==========
  'external.api': {
    response: { type: 'object', description: 'API 响应', required: true },
    status: { type: 'number', description: 'HTTP 状态码', required: true },
    headers: { type: 'object', description: '响应头' },
    body: { type: 'any', description: '响应体' },
  },
  'api.http': {
    response: { type: 'object', description: 'API 响应', required: true },
    status: { type: 'number', description: 'HTTP 状态码', required: true },
    headers: { type: 'object', description: '响应头' },
    body: { type: 'any', description: '响应体' },
  },

  // ========== MCP 工具节点 ==========
  'mcp.tool': {
    result: { type: 'any', description: '工具执行结果', required: true },
    success: { type: 'boolean', description: '执行是否成功' },
    error: { type: 'string', description: '错误信息（如果有）' },
  },

  // ========== 控制流节点 ==========
  'control.if': {
    result: { type: 'boolean', description: '条件判断结果', required: true },
    branch: { type: 'string', description: '执行的分支（true/false）' },
  },
  'control.switch': {
    branch: { type: 'string', description: '匹配的分支', required: true },
    value: { type: 'any', description: '分支值' },
  },
  'control.parallel': {
    results: { type: 'array', description: '并行执行结果列表', required: true },
    count: { type: 'number', description: '结果数量' },
  },
  'control.delay': {
    elapsed: { type: 'number', description: '延迟时间（毫秒）', required: true },
  },
  'control.retry': {
    result: { type: 'any', description: '最终执行结果', required: true },
    attempts: { type: 'number', description: '尝试次数' },
    success: { type: 'boolean', description: '是否成功' },
  },

  // ========== 触发器节点 ==========
  'trigger.cron': {
    timestamp: { type: 'number', description: '触发时间戳', required: true },
    schedule: { type: 'string', description: 'Cron 表达式' },
  },
  'trigger.webhook': {
    request: { type: 'object', description: 'Webhook 请求数据', required: true },
    headers: { type: 'object', description: '请求头' },
    body: { type: 'any', description: '请求体' },
    query: { type: 'object', description: '查询参数' },
  },
  'trigger.feishu.callback': {
    event: { type: 'object', description: '飞书回调事件', required: true },
    action: { type: 'object', description: '交互动作' },
    message: { type: 'object', description: '消息数据' },
  },

  // ========== 通用节点 ==========
  'task': {
    result: { type: 'any', description: '节点执行结果', required: true },
  },
  'flow.start': {
    input: { type: 'object', description: '工作流输入', required: true },
  },
  'flow.end': {
    output: { type: 'any', description: '工作流输出', required: true },
  },

  // ========== 数据库节点 ==========
  'db.query': {
    rows: { type: 'array', description: '查询结果行', required: true },
    count: { type: 'number', description: '结果数量' },
  },
  'db.insert': {
    success: { type: 'boolean', description: '插入是否成功', required: true },
    insertedId: { type: 'string', description: '插入的ID' },
    count: { type: 'number', description: '插入数量' },
  },

  // ========== 向量数据库节点 ==========
  'vectordb.query': {
    results: { type: 'array', description: '检索结果', required: true },
    scores: { type: 'array', description: '相似度分数' },
    count: { type: 'number', description: '结果数量' },
  },
  'vectordb.upsert': {
    success: { type: 'boolean', description: '写入是否成功', required: true },
    count: { type: 'number', description: '写入数量' },
  },
  'pinecone.query': {
    matches: { type: 'array', description: '匹配结果', required: true },
    count: { type: 'number', description: '匹配数量' },
  },
  'pinecone.upsert': {
    success: { type: 'boolean', description: '写入是否成功', required: true },
    count: { type: 'number', description: '写入数量' },
  },
  'weaviate.query': {
    data: { type: 'array', description: '查询结果', required: true },
    count: { type: 'number', description: '结果数量' },
  },

  // ========== LLM 节点 ==========
  'llm.chat': {
    message: { type: 'string', description: 'LLM 回复', required: true },
    tokens: { type: 'number', description: '使用的 token 数量' },
    model: { type: 'string', description: '使用的模型' },
  },
  'llm.tools': {
    result: { type: 'any', description: '工具调用结果', required: true },
    calls: { type: 'array', description: '工具调用列表' },
  },

  // ========== 转换节点 ==========
  'transform.map': {
    result: { type: 'array', description: '映射结果', required: true },
    count: { type: 'number', description: '结果数量' },
  },
  'transform.filter': {
    result: { type: 'array', description: '过滤结果', required: true },
    count: { type: 'number', description: '结果数量' },
  },
  'transform.foreach': {
    results: { type: 'array', description: '遍历结果', required: true },
    count: { type: 'number', description: '结果数量' },
  },

  // ========== 通知节点 ==========
  'notify.email': {
    success: { type: 'boolean', description: '发送是否成功', required: true },
    messageId: { type: 'string', description: '消息ID' },
  },
  'notify.sms': {
    success: { type: 'boolean', description: '发送是否成功', required: true },
    messageId: { type: 'string', description: '消息ID' },
  },

  // ========== 脚本节点 ==========
  'script': {
    result: { type: 'any', description: '脚本执行结果', required: true },
    output: { type: 'string', description: '标准输出' },
    error: { type: 'string', description: '错误输出（如果有）' },
  },

  // ========== 变量节点 ==========
  'var': {
    value: { type: 'any', description: '变量值', required: true },
  },
}

/**
 * 获取节点的输出 Schema
 * 优先从注册表获取，插件节点从 manifest 获取
 */
export function getNodeOutputSchema(
  nodeType: string,
  nodeData?: any
): NodeOutputSchema | null {
  // 1. 优先从注册表获取
  const schema = NODE_OUTPUT_SCHEMAS[nodeType]
  if (schema) {
    return schema
  }

  // 2. 插件节点从 manifest 获取
  if (nodeType === 'plugin.trigger' || nodeType === 'plugin.tool') {
    const outputSchema = nodeData?.config?.outputSchema || nodeData?.manifest?.tool?.output_schema || nodeData?.manifest?.trigger?.events?.[0]?.output_schema
    if (outputSchema?.properties) {
      const result: NodeOutputSchema = {}
      Object.entries(outputSchema.properties).forEach(([key, schema]: [string, any]) => {
        result[key] = {
          type: schema.type || 'any',
          description: schema.description,
          required: outputSchema.required?.includes(key),
        }
      })
      return result
    }
    // 如果没有定义，返回默认结构
    return nodeType === 'plugin.trigger'
      ? NODE_OUTPUT_SCHEMAS['plugin.trigger']
      : NODE_OUTPUT_SCHEMAS['plugin.tool']
  }

  // 3. 默认返回通用节点输出
  return NODE_OUTPUT_SCHEMAS['task'] || null
}

/**
 * 获取节点的输出变量列表
 */
export function getNodeOutputs(
  nodeType: string,
  nodeData?: any
): Array<{ key: string; type: string; description?: string; required?: boolean }> {
  const schema = getNodeOutputSchema(nodeType, nodeData)
  if (!schema) {
    return [{ key: 'result', type: 'any', description: '节点执行结果' }]
  }

  return Object.entries(schema).map(([key, def]) => ({
    key,
    type: def.type,
    description: def.description,
    required: def.required,
  }))
}




