#!/usr/bin/env node
/**
 * GAAS Platform GEP Evolution MCP Server
 *
 * 将 Agent 基因进化协议 (GEP) 能力通过 MCP 协议暴露给外部 AI 客户端
 * (Claude Desktop、Cursor、Windsurf 等)。
 *
 * 工具调用转发到 GAAS Platform 后端 API /api/v1/agents/{agentId}/evolution/
 *
 * 参考来源: references/gep-mcp-server/src/index.js (EvoMap 原版，本地文件存储)
 * 适配改造: 本地文件存储 → GAAS Backend REST API，多租户 agentId 隔离
 */

import { Server } from '@modelcontextprotocol/sdk/server/index.js';
import { StdioServerTransport } from '@modelcontextprotocol/sdk/server/stdio.js';
import {
  CallToolRequestSchema,
  ListToolsRequestSchema,
  ListResourcesRequestSchema,
  ReadResourceRequestSchema,
} from '@modelcontextprotocol/sdk/types.js';

// ---------------------------------------------------------------------------
// 配置（环境变量）
// ---------------------------------------------------------------------------

const GAAS_API_URL = (process.env.GAAS_API_URL || 'http://localhost:8051').replace(/\/$/, '');
const GAAS_API_TOKEN = process.env.GAAS_API_TOKEN || '';
const DEFAULT_AGENT_ID = process.env.DEFAULT_AGENT_ID || '';
const REQUEST_TIMEOUT_MS = 30_000;

// ---------------------------------------------------------------------------
// HTTP 工具函数
// ---------------------------------------------------------------------------

/**
 * 向 GAAS 后端发起请求，自动附加认证 Token 和超时控制。
 * @param {string} method  - HTTP 方法，例如 'GET'、'POST'
 * @param {string} path    - 相对路径，例如 /api/v1/agents/xxx/evolution/status
 * @param {unknown} [body] - 请求体（自动 JSON 序列化）
 * @returns {Promise<unknown>} 解析后的 JSON 响应体
 */
async function callGaasAPI(method, path, body = null) {
  const url = `${GAAS_API_URL}${path}`;
  const headers = {
    'Content-Type': 'application/json',
    Accept: 'application/json',
    ...(GAAS_API_TOKEN ? { Authorization: `Bearer ${GAAS_API_TOKEN}` } : {}),
  };

  const options = {
    method,
    headers,
    signal: AbortSignal.timeout(REQUEST_TIMEOUT_MS),
  };
  if (body !== null) {
    options.body = JSON.stringify(body);
  }

  const res = await fetch(url, options);
  if (!res.ok) {
    const text = await res.text().catch(() => '');
    throw new Error(`API error ${res.status}: ${text || res.statusText}`);
  }
  return res.json();
}

/**
 * 解析 agentId：优先用参数传入，其次用环境变量默认值。
 * @param {unknown} args - 工具参数对象
 * @returns {string}
 */
function resolveAgentId(args) {
  const id = (args?.agentId) || DEFAULT_AGENT_ID;
  if (!id) {
    throw new Error(
      'agentId 为必填项。请在工具参数中传入 agentId，或设置环境变量 DEFAULT_AGENT_ID。'
    );
  }
  return String(id);
}

/**
 * 将工具返回数据格式化为对用户友好的文本，再包装为 MCP 响应。
 * @param {string} toolName - 工具名称，用于选择格式化策略
 * @param {unknown} data    - 后端返回的数据
 * @returns {{ content: Array<{type: string, text: string}> }}
 */
function formatResponse(toolName, data) {
  let text;
  try {
    text = formatForTool(toolName, data);
  } catch (_) {
    text = JSON.stringify(data, null, 2);
  }
  return { content: [{ type: 'text', text }] };
}

/**
 * 根据工具名称将 API 响应格式化为可读文本。
 * @param {string} toolName
 * @param {unknown} data
 * @returns {string}
 */
function formatForTool(toolName, data) {
  const d = data ?? {};

  switch (toolName) {
    case 'gep_status': {
      const lines = [
        '## Agent 进化状态',
        '',
        `- 进化总次数: ${d.total_evolutions ?? d.evolution_count ?? 'N/A'}`,
        `- 成功率: ${d.success_rate !== undefined ? `${(d.success_rate * 100).toFixed(1)}%` : 'N/A'}`,
        `- 活跃基因数: ${d.active_gene_count ?? d.gene_count ?? 'N/A'}`,
        `- 当前策略: ${d.current_strategy ?? 'N/A'}`,
        `- 运行中: ${d.is_running !== undefined ? (d.is_running ? '是' : '否') : 'N/A'}`,
      ];
      if (d.recent_events?.length) {
        lines.push('', '### 最近事件', '');
        for (const ev of d.recent_events.slice(0, 5)) {
          lines.push(`- [${ev.status ?? ev.outcome ?? '?'}] ${ev.summary ?? ev.id ?? JSON.stringify(ev)}`);
        }
      }
      return lines.join('\n');
    }

    case 'gep_evolve': {
      const lines = [
        '## GEP 进化计划',
        '',
      ];
      if (d.prompt) {
        lines.push('### 进化提示词（请按以下步骤执行）', '', d.prompt, '');
      }
      if (d.selected_gene) {
        const g = d.selected_gene;
        lines.push(`### 选中基因: ${g.id ?? 'N/A'} (${g.category ?? ''})`, '');
        if (g.strategy?.length) {
          lines.push('**策略步骤:**');
          g.strategy.forEach((step, i) => lines.push(`${i + 1}. ${step}`));
          lines.push('');
        }
      }
      if (d.signals?.length) {
        lines.push(`### 检测到的信号`, `- ${d.signals.join('\n- ')}`);
      }
      if (d.event_id ?? d.mutation?.id) {
        lines.push('', `> 事件 ID: \`${d.event_id ?? d.mutation?.id}\` — 执行完毕后请调用 \`gep_record_outcome\` 提交结果。`);
      }
      return lines.join('\n');
    }

    case 'gep_recall': {
      const matches = d.matches ?? d.results ?? [];
      const lines = [
        `## 记忆检索结果（共 ${matches.length} 条）`,
        '',
      ];
      if (matches.length === 0) {
        lines.push('未找到相关历史经验。');
      } else {
        for (const m of matches) {
          lines.push(
            `### ${m.id ?? m.node_id ?? '记忆节点'}`,
            `- 相关性: ${m.similarity !== undefined ? `${(m.similarity * 100).toFixed(0)}%` : 'N/A'}`,
            `- 类型: ${m.type ?? m.kind ?? 'N/A'}`,
            `- 内容: ${m.summary ?? m.content ?? JSON.stringify(m)}`,
            ''
          );
        }
      }
      return lines.join('\n');
    }

    case 'gep_record_outcome': {
      const lines = [
        '## 进化结果已记录',
        '',
        `- 状态: ${d.status ?? data?.status ?? 'N/A'}`,
        `- 更新后成功率: ${d.success_rate !== undefined ? `${(d.success_rate * 100).toFixed(1)}%` : 'N/A'}`,
        `- RL 奖励值: ${d.reward ?? d.rl_reward ?? 'N/A'}`,
      ];
      if (d.message) lines.push(`- 消息: ${d.message}`);
      return lines.join('\n');
    }

    case 'gep_list_genes': {
      const genes = d.genes ?? d.data ?? (Array.isArray(d) ? d : []);
      const lines = [
        `## 基因库（共 ${d.total ?? genes.length} 个）`,
        '',
      ];
      if (genes.length === 0) {
        lines.push('基因库为空，请使用 `gep_install_gene` 安装基因。');
      } else {
        for (const g of genes) {
          lines.push(
            `### ${g.id ?? g.name ?? '未命名'}  [${g.category ?? '?'}]`,
            `- 触发信号: ${(g.signals_match ?? g.trigger_signals ?? []).join(', ') || 'N/A'}`,
            `- 成功率: ${g.success_rate !== undefined ? `${(g.success_rate * 100).toFixed(1)}%` : 'N/A'}`,
            ''
          );
        }
      }
      return lines.join('\n');
    }

    case 'gep_install_gene': {
      const lines = [
        '## 基因安装成功',
        '',
        `- 基因 ID: \`${d.gene_id ?? d.id ?? 'N/A'}\``,
        `- 类别: ${d.category ?? 'N/A'}`,
      ];
      if (d.message) lines.push(`- 消息: ${d.message}`);
      return lines.join('\n');
    }

    case 'gep_solidify': {
      const lines = [
        '## 经验固化成功',
        '',
        `- Capsule ID: \`${d.capsule_id ?? d.id ?? 'N/A'}\``,
        `- 摘要: ${d.summary ?? 'N/A'}`,
      ];
      if (d.published_at) lines.push(`- 发布时间: ${d.published_at}`);
      return lines.join('\n');
    }

    case 'gep_set_strategy': {
      return [
        '## 进化策略已更新',
        '',
        `- 新策略: ${d.strategy ?? data?.strategy ?? 'N/A'}`,
        d.message ? `- 消息: ${d.message}` : '',
      ].filter(Boolean).join('\n');
    }

    default:
      return JSON.stringify(data, null, 2);
  }
}

/**
 * 将错误包装为 MCP 标准错误格式。
 * @param {Error|string} err
 * @returns {{ content: Array<{type: string, text: string}>, isError: true }}
 */
function fail(err) {
  const message = err instanceof Error ? err.message : String(err);
  // 对 API 不可达的情况给出更友好的提示
  const friendly = message.includes('fetch failed') || message.includes('ECONNREFUSED')
    ? `GAAS API 不可达（${GAAS_API_URL}）。请确认后端服务已启动，并检查 GAAS_API_URL 环境变量。\n\n原始错误: ${message}`
    : message;
  return {
    content: [{ type: 'text', text: `错误: ${friendly}` }],
    isError: true,
  };
}

// ---------------------------------------------------------------------------
// MCP Server 初始化
// ---------------------------------------------------------------------------

const server = new Server(
  { name: 'gaas-gep-evolution-mcp', version: '1.0.0' },
  { capabilities: { tools: {}, resources: {} } }
);

// ---------------------------------------------------------------------------
// 工具列表
// ---------------------------------------------------------------------------

server.setRequestHandler(ListToolsRequestSchema, async () => ({
  tools: [
    {
      name: 'gep_status',
      description:
        '获取 Agent 当前进化状态。返回进化次数、成功率、活跃基因数、当前策略和运行状态。' +
        ' Get current Agent evolution status including evolution count, success rate, active gene count, current strategy, and running state.',
      inputSchema: {
        type: 'object',
        properties: {
          agentId: {
            type: 'string',
            description: 'Agent ID。若已设置 DEFAULT_AGENT_ID 环境变量则可省略。',
          },
        },
      },
    },
    {
      name: 'gep_evolve',
      description:
        '触发一次 Agent 进化周期（信号提取→基因选择→变异→生成提示词）。' +
        ' Trigger a GEP evolution cycle. Returns the GEP prompt for AI to execute, selected gene, and detected signals.' +
        ' 遇到无法解决的问题或希望习得新能力时调用。',
      inputSchema: {
        type: 'object',
        properties: {
          agentId: {
            type: 'string',
            description: 'Agent ID。若已设置 DEFAULT_AGENT_ID 环境变量则可省略。',
          },
          context: {
            type: 'string',
            description: '当前执行上下文：错误日志、用户请求或描述待进化问题的文本。',
          },
          intent: {
            type: 'string',
            enum: ['repair', 'optimize', 'innovate'],
            description: '可选：强制指定进化意图。缺省时系统从信号自动推断。',
          },
          strategy: {
            type: 'string',
            description: '可选：指定使用的进化策略名称。',
          },
        },
        required: ['context'],
      },
    },
    {
      name: 'gep_recall',
      description:
        '从记忆图检索相关历史经验，返回 signal-gene-outcome 映射列表。' +
        ' Query the memory graph for relevant past experience. Use this before evolving to check if similar situations were handled before.',
      inputSchema: {
        type: 'object',
        properties: {
          agentId: {
            type: 'string',
            description: 'Agent ID。若已设置 DEFAULT_AGENT_ID 环境变量则可省略。',
          },
          query: {
            type: 'string',
            description: '自然语言描述，说明想从进化历史中查找什么。',
          },
          limit: {
            type: 'number',
            description: '返回结果数上限（默认 10，最大 50）。',
          },
        },
        required: ['query'],
      },
    },
    {
      name: 'gep_record_outcome',
      description:
        '记录进化结果（成功/失败/跳过），更新基因成功率和 RL 奖励。' +
        ' Record the outcome of an evolution attempt. Must be called after applying the evolution plan.',
      inputSchema: {
        type: 'object',
        properties: {
          agentId: {
            type: 'string',
            description: 'Agent ID。若已设置 DEFAULT_AGENT_ID 环境变量则可省略。',
          },
          eventId: {
            type: 'string',
            description: '进化事件 ID（来自 gep_evolve 的返回值）。',
          },
          status: {
            type: 'string',
            enum: ['success', 'failed', 'skipped'],
            description: '进化结果：success、failed 或 skipped。',
          },
          summary: {
            type: 'string',
            description: '对进化结果的简要描述。',
          },
          metrics: {
            type: 'object',
            description: '可选：量化指标，例如 { "score": 0.85, "latency_ms": 120 }。',
          },
        },
        required: ['eventId', 'status', 'summary'],
      },
    },
    {
      name: 'gep_list_genes',
      description:
        '列出 Agent 基因库中可用的进化基因。每个基因包含 ID、名称、成功率和触发信号。' +
        ' List all available evolution genes. Returns gene ID, name, success rate, and trigger signals.',
      inputSchema: {
        type: 'object',
        properties: {
          agentId: {
            type: 'string',
            description: 'Agent ID。若已设置 DEFAULT_AGENT_ID 环境变量则可省略。',
          },
          category: {
            type: 'string',
            enum: ['repair', 'optimize', 'innovate'],
            description: '可选：按类别过滤。',
          },
        },
      },
    },
    {
      name: 'gep_install_gene',
      description:
        '安装新基因到 Agent 基因库。' +
        ' Install a new gene (evolution strategy) into the Agent\'s gene pool.',
      inputSchema: {
        type: 'object',
        properties: {
          agentId: {
            type: 'string',
            description: 'Agent ID。若已设置 DEFAULT_AGENT_ID 环境变量则可省略。',
          },
          gene: {
            type: 'object',
            description: 'Gene 定义对象，包含 name、category、signalsMatch、strategy 等字段。',
            properties: {
              name: { type: 'string', description: '基因名称。' },
              category: {
                type: 'string',
                enum: ['repair', 'optimize', 'innovate'],
                description: '基因类别。',
              },
              signalsMatch: {
                type: 'array',
                items: { type: 'string' },
                description: '触发信号列表，例如 ["log_error", "api_timeout"]。',
              },
              strategy: {
                type: 'array',
                items: { type: 'string' },
                description: '策略步骤列表，按顺序执行。',
              },
              constraints: {
                type: 'object',
                description: '可选：约束条件，例如 { "max_files": 5 }。',
              },
            },
            required: ['name', 'category', 'signalsMatch', 'strategy'],
          },
        },
        required: ['gene'],
      },
    },
    {
      name: 'gep_solidify',
      description:
        '将成功的进化经验固化为 Capsule 并发布到 GAAS Hub，供其他 Agent 学习。' +
        ' Solidify a successful evolution into a reusable Capsule and publish to GAAS Hub.',
      inputSchema: {
        type: 'object',
        properties: {
          agentId: {
            type: 'string',
            description: 'Agent ID。若已设置 DEFAULT_AGENT_ID 环境变量则可省略。',
          },
          eventId: {
            type: 'string',
            description: '要固化的进化事件 ID（来自 gep_evolve）。',
          },
        },
        required: ['eventId'],
      },
    },
    {
      name: 'gep_set_strategy',
      description:
        '设置 Agent 的进化策略模式。' +
        ' Set the evolution strategy mode for the Agent.' +
        ' balanced=均衡, innovate=创新优先, harden=稳定优先, repair-only=仅修复。',
      inputSchema: {
        type: 'object',
        properties: {
          agentId: {
            type: 'string',
            description: 'Agent ID。若已设置 DEFAULT_AGENT_ID 环境变量则可省略。',
          },
          strategy: {
            type: 'string',
            enum: ['balanced', 'innovate', 'harden', 'repair-only'],
            description: '进化策略模式。',
          },
        },
        required: ['strategy'],
      },
    },
  ],
}));

// ---------------------------------------------------------------------------
// 工具调用处理
// ---------------------------------------------------------------------------

server.setRequestHandler(CallToolRequestSchema, async (request) => {
  const { name, arguments: args } = request.params;

  try {
    switch (name) {
      // -----------------------------------------------------------------------
      // gep_status: GET /api/v1/agents/{agentId}/evolution/status
      // -----------------------------------------------------------------------
      case 'gep_status': {
        const agentId = resolveAgentId(args);
        const data = await callGaasAPI(
          'GET',
          `/api/v1/agents/${encodeURIComponent(agentId)}/evolution/status`
        );
        return formatResponse('gep_status', data);
      }

      // -----------------------------------------------------------------------
      // gep_evolve: POST /api/v1/agents/{agentId}/evolution/evolve
      // -----------------------------------------------------------------------
      case 'gep_evolve': {
        const agentId = resolveAgentId(args);
        const payload = {
          context: args.context,
          ...(args.intent ? { intent: args.intent } : {}),
          ...(args.strategy ? { strategy: args.strategy } : {}),
        };
        const data = await callGaasAPI(
          'POST',
          `/api/v1/agents/${encodeURIComponent(agentId)}/evolution/evolve`,
          payload
        );
        return formatResponse('gep_evolve', data);
      }

      // -----------------------------------------------------------------------
      // gep_recall: GET /api/v1/agents/{agentId}/evolution/memory?query=...&limit=...
      // -----------------------------------------------------------------------
      case 'gep_recall': {
        const agentId = resolveAgentId(args);
        const limit = Math.min(Math.max(1, parseInt(args?.limit, 10) || 10), 50);
        const qs = new URLSearchParams({
          query: String(args?.query ?? ''),
          limit: String(limit),
        });
        const data = await callGaasAPI(
          'GET',
          `/api/v1/agents/${encodeURIComponent(agentId)}/evolution/memory?${qs}`
        );
        return formatResponse('gep_recall', data);
      }

      // -----------------------------------------------------------------------
      // gep_record_outcome: POST /api/v1/agents/{agentId}/evolution/events/{eventId}/outcome
      // -----------------------------------------------------------------------
      case 'gep_record_outcome': {
        const agentId = resolveAgentId(args);
        if (!args?.eventId) return fail('eventId 为必填项。');
        if (!args?.status) return fail('status 为必填项（success、failed 或 skipped）。');
        if (!['success', 'failed', 'skipped'].includes(args.status)) {
          return fail('status 必须为 "success"、"failed" 或 "skipped"。');
        }
        if (!args?.summary) return fail('summary 为必填项。');

        const payload = {
          status: args.status,
          summary: args.summary,
          ...(args.metrics ? { metrics: args.metrics } : {}),
        };
        const data = await callGaasAPI(
          'POST',
          `/api/v1/agents/${encodeURIComponent(agentId)}/evolution/events/${encodeURIComponent(args.eventId)}/outcome`,
          payload
        );
        return formatResponse('gep_record_outcome', data);
      }

      // -----------------------------------------------------------------------
      // gep_list_genes: GET /api/v1/agents/{agentId}/evolution/genes[?category=...]
      // -----------------------------------------------------------------------
      case 'gep_list_genes': {
        const agentId = resolveAgentId(args);
        const qs = args?.category
          ? `?category=${encodeURIComponent(args.category)}`
          : '';
        const data = await callGaasAPI(
          'GET',
          `/api/v1/agents/${encodeURIComponent(agentId)}/evolution/genes${qs}`
        );
        return formatResponse('gep_list_genes', data);
      }

      // -----------------------------------------------------------------------
      // gep_install_gene: POST /api/v1/agents/{agentId}/evolution/genes
      // -----------------------------------------------------------------------
      case 'gep_install_gene': {
        const agentId = resolveAgentId(args);
        const gene = args?.gene;
        if (!gene || !gene.name || !gene.category) {
          return fail('gene 对象无效：必须包含 name、category、signalsMatch 和 strategy 字段。');
        }
        const data = await callGaasAPI(
          'POST',
          `/api/v1/agents/${encodeURIComponent(agentId)}/evolution/genes`,
          { gene }
        );
        return formatResponse('gep_install_gene', data);
      }

      // -----------------------------------------------------------------------
      // gep_solidify: POST /api/v1/agents/{agentId}/evolution/solidify
      // -----------------------------------------------------------------------
      case 'gep_solidify': {
        const agentId = resolveAgentId(args);
        if (!args?.eventId) return fail('eventId 为必填项。');
        const data = await callGaasAPI(
          'POST',
          `/api/v1/agents/${encodeURIComponent(agentId)}/evolution/solidify`,
          { event_id: args.eventId }
        );
        return formatResponse('gep_solidify', data);
      }

      // -----------------------------------------------------------------------
      // gep_set_strategy: PUT /api/v1/agents/{agentId}/evolution/strategy
      // -----------------------------------------------------------------------
      case 'gep_set_strategy': {
        const agentId = resolveAgentId(args);
        const validStrategies = ['balanced', 'innovate', 'harden', 'repair-only'];
        if (!args?.strategy || !validStrategies.includes(args.strategy)) {
          return fail(`strategy 必须为以下之一: ${validStrategies.join(', ')}`);
        }
        const data = await callGaasAPI(
          'PUT',
          `/api/v1/agents/${encodeURIComponent(agentId)}/evolution/strategy`,
          { strategy: args.strategy }
        );
        return formatResponse('gep_set_strategy', { ...data, strategy: args.strategy });
      }

      default:
        return fail(`未知工具: ${name}`);
    }
  } catch (err) {
    return fail(err);
  }
});

// ---------------------------------------------------------------------------
// 资源列表（GEP 协议规范 + API 端点说明）
// ---------------------------------------------------------------------------

server.setRequestHandler(ListResourcesRequestSchema, async () => ({
  resources: [
    {
      uri: 'gaas-gep://spec',
      name: 'GEP Protocol Specification',
      description: 'GEP (Genome Evolution Protocol) 协议规范说明',
      mimeType: 'text/markdown',
    },
    {
      uri: 'gaas-gep://endpoints',
      name: 'GAAS GEP API Endpoints',
      description: '本 MCP Server 对应的 GAAS 后端 API 端点列表',
      mimeType: 'text/markdown',
    },
  ],
}));

server.setRequestHandler(ReadResourceRequestSchema, async (request) => {
  const { uri } = request.params;

  switch (uri) {
    case 'gaas-gep://spec': {
      const spec = `# GEP (Genome Evolution Protocol) 规范

## 核心概念

- **Gene（基因）**: 一种进化策略，包含触发信号、操作步骤和约束条件。
- **Signal（信号）**: 触发进化的检测信号，例如 \`log_error\`、\`user_feature_request\`。
- **Mutation（变异）**: 一次进化行动计划，关联基因和目标。
- **Capsule（胶囊）**: 固化的成功进化经验，可在 GAAS Hub 中共享。
- **Memory Graph（记忆图）**: 记录历史 signal-gene-outcome 的知识图谱。

## 进化流程

1. **提取信号** → 从上下文中识别触发信号
2. **选择基因** → 根据信号匹配最合适的进化策略
3. **生成变异** → 创建进化行动计划（返回 GEP Prompt）
4. **执行变异** → AI 客户端按 GEP Prompt 执行
5. **记录结果** → 调用 \`gep_record_outcome\` 提交反馈
6. **固化胶囊** → 成功后可调用 \`gep_solidify\` 发布经验到 Hub

## 信号类型

| 信号 | 描述 |
|------|------|
| \`log_error\` | 检测到错误日志 |
| \`user_feature_request\` | 用户请求新功能 |
| \`user_improvement_suggestion\` | 用户建议改进 |
| \`perf_bottleneck\` | 性能瓶颈 |
| \`capability_gap\` | 能力缺口 |
| \`stable_success_plateau\` | 稳定成功期（适合创新） |

## 进化意图

| 意图 | 触发条件 | 目标 |
|------|---------|------|
| \`repair\` | 错误信号 | 减少运行时错误，提升稳定性 |
| \`optimize\` | 改进建议 | 提升成功率和效率 |
| \`innovate\` | 功能请求/能力缺口 | 探索新策略组合 |

## 进化策略模式

| 策略 | 说明 |
|------|------|
| \`balanced\` | 均衡模式（默认） |
| \`innovate\` | 创新优先 |
| \`harden\` | 稳定/加固优先 |
| \`repair-only\` | 仅修复错误 |
`;
      return { contents: [{ uri, mimeType: 'text/markdown', text: spec }] };
    }

    case 'gaas-gep://endpoints': {
      const endpoints = `# GAAS GEP Evolution API 端点

基础 URL: \`${GAAS_API_URL}\`

| 工具 | 方法 | 路径 |
|------|------|------|
| \`gep_status\` | GET | \`/api/v1/agents/{agentId}/evolution/status\` |
| \`gep_evolve\` | POST | \`/api/v1/agents/{agentId}/evolution/evolve\` |
| \`gep_recall\` | GET | \`/api/v1/agents/{agentId}/evolution/memory?query=...&limit=...\` |
| \`gep_record_outcome\` | POST | \`/api/v1/agents/{agentId}/evolution/events/{eventId}/outcome\` |
| \`gep_list_genes\` | GET | \`/api/v1/agents/{agentId}/evolution/genes[?category=...]\` |
| \`gep_install_gene\` | POST | \`/api/v1/agents/{agentId}/evolution/genes\` |
| \`gep_solidify\` | POST | \`/api/v1/agents/{agentId}/evolution/solidify\` |
| \`gep_set_strategy\` | PUT | \`/api/v1/agents/{agentId}/evolution/strategy\` |

## 认证

所有请求携带 \`Authorization: Bearer <GAAS_API_TOKEN>\` 请求头。

## 超时

请求超时时间：${REQUEST_TIMEOUT_MS / 1000} 秒。
`;
      return { contents: [{ uri, mimeType: 'text/markdown', text: endpoints }] };
    }

    default:
      throw new Error(`未知资源: ${uri}`);
  }
});

// ---------------------------------------------------------------------------
// 启动
// ---------------------------------------------------------------------------

async function main() {
  // 启动时打印配置摘要到 stderr（不影响 MCP stdio 协议）
  console.error('[gaas-gep-mcp] GAAS GEP Evolution MCP Server 启动中...');
  console.error(`[gaas-gep-mcp] GAAS API URL   : ${GAAS_API_URL}`);
  console.error(`[gaas-gep-mcp] API Token      : ${GAAS_API_TOKEN ? '已配置（已隐藏）' : '未配置（匿名模式）'}`);
  console.error(`[gaas-gep-mcp] Default AgentId: ${DEFAULT_AGENT_ID || '未设置（需在工具参数中传入）'}`);
  console.error(`[gaas-gep-mcp] 请求超时       : ${REQUEST_TIMEOUT_MS / 1000}s`);

  const transport = new StdioServerTransport();
  await server.connect(transport);
  console.error('[gaas-gep-mcp] 已就绪，通过 stdio 接受 MCP 请求。');
}

main().catch((err) => {
  console.error('[gaas-gep-mcp] 致命错误:', err);
  process.exit(1);
});


import { Server } from '@modelcontextprotocol/sdk/server/index.js';
import { StdioServerTransport } from '@modelcontextprotocol/sdk/server/stdio.js';
import {
  CallToolRequestSchema,
  ListToolsRequestSchema,
  ListResourcesRequestSchema,
  ReadResourceRequestSchema,
} from '@modelcontextprotocol/sdk/types.js';

// ---------------------------------------------------------------------------
// 配置
// ---------------------------------------------------------------------------

const GAAS_API_URL = (process.env.GAAS_API_URL || 'http://localhost:8051').replace(/\/$/, '');
const GAAS_API_TOKEN = process.env.GAAS_API_TOKEN || '';
const DEFAULT_AGENT_ID = process.env.DEFAULT_AGENT_ID || '';
const REQUEST_TIMEOUT_MS = 30_000;

// ---------------------------------------------------------------------------
// HTTP 工具函数
// ---------------------------------------------------------------------------

/**
 * 向 GAAS 后端发起请求，自动附加认证 Token 和超时控制。
 * @param {string} path   - 相对路径，例如 /api/v1/agent/xxx/evolution/evolve
 * @param {object} options - fetch 选项
 * @returns {Promise<unknown>} 解析后的 JSON 响应体
 */
async function gaasRequest(path, options = {}) {
  const url = `${GAAS_API_URL}${path}`;
  const headers = {
    'Content-Type': 'application/json',
    Accept: 'application/json',
    ...(GAAS_API_TOKEN ? { Authorization: `Bearer ${GAAS_API_TOKEN}` } : {}),
    ...(options.headers || {}),
  };

  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), REQUEST_TIMEOUT_MS);

  try {
    const res = await fetch(url, {
      ...options,
      headers,
      signal: controller.signal,
    });

    if (!res.ok) {
      const body = await res.text().catch(() => '');
      throw new Error(`GAAS API ${res.status}: ${body || res.statusText}`);
    }

    return await res.json();
  } finally {
    clearTimeout(timer);
  }
}

/**
 * 解析 agentId：优先用参数传入，其次用环境变量默认值。
 * @param {unknown} args - 工具参数对象
 * @returns {string}
 */
function resolveAgentId(args) {
  const id = args?.agentId || DEFAULT_AGENT_ID;
  if (!id) {
    throw new Error(
      'agentId 为必填项。请在工具参数中传入 agentId，或设置环境变量 DEFAULT_AGENT_ID。'
    );
  }
  return String(id);
}

/**
 * 将工具调用结果包装为 MCP 标准格式。
 * @param {unknown} data
 * @returns {{ content: Array<{type: string, text: string}> }}
 */
function ok(data) {
  return { content: [{ type: 'text', text: JSON.stringify(data, null, 2) }] };
}

/**
 * 将错误包装为 MCP 标准错误格式。
 * @param {Error|string} err
 * @returns {{ content: Array<{type: string, text: string}>, isError: true }}
 */
function fail(err) {
  const message = err instanceof Error ? err.message : String(err);
  return {
    content: [{ type: 'text', text: `错误 / Error: ${message}` }],
    isError: true,
  };
}

// ---------------------------------------------------------------------------
// MCP Server 初始化
// ---------------------------------------------------------------------------

const server = new Server(
  { name: 'gaas-gep-evolution-mcp', version: '1.0.0' },
  { capabilities: { tools: {}, resources: {} } }
);

// ---------------------------------------------------------------------------
// 工具列表
// ---------------------------------------------------------------------------

server.setRequestHandler(ListToolsRequestSchema, async () => ({
  tools: [
    {
      name: 'gep_evolve',
      description:
        '触发一次 Agent 进化周期（信号提取→基因选择→变异→生成提示词）。' +
        'Trigger a GEP evolution cycle: signal extraction → gene selection → mutation → prompt generation.' +
        ' 遇到无法解决的问题或希望习得新能力时调用。',
      inputSchema: {
        type: 'object',
        properties: {
          agentId: {
            type: 'string',
            description: 'Agent ID。未设置 DEFAULT_AGENT_ID 时为必填。',
          },
          context: {
            type: 'string',
            description: '当前执行上下文：错误日志、用户请求或描述待进化问题的文本。',
          },
          intent: {
            type: 'string',
            enum: ['repair', 'optimize', 'innovate'],
            description: '可选：强制指定进化意图。缺省时系统从信号自动推断。',
          },
          strategy: {
            type: 'string',
            description: '可选：指定使用的进化策略名称。',
          },
        },
        required: ['context'],
      },
    },
    {
      name: 'gep_recall',
      description:
        '从记忆图查询相关历史经验，返回 signal-gene-outcome 映射。' +
        ' Query the memory graph for relevant past experience (signal-gene-outcome mappings).' +
        ' 遇到类似问题时先调用，确认是否有历史解决方案。',
      inputSchema: {
        type: 'object',
        properties: {
          agentId: {
            type: 'string',
            description: 'Agent ID。未设置 DEFAULT_AGENT_ID 时为必填。',
          },
          query: {
            type: 'string',
            description: '自然语言描述，说明想从进化历史中查找什么。',
          },
          limit: {
            type: 'number',
            description: '返回结果数上限（默认 10，最大 50）。',
          },
        },
        required: ['query'],
      },
    },
    {
      name: 'gep_record_outcome',
      description:
        '记录进化结果（成功/失败），用于更新基因成功率和记忆图。' +
        ' Record the outcome of an evolution attempt to update gene success rates.' +
        ' 应用进化方案后必须调用，提供反馈。',
      inputSchema: {
        type: 'object',
        properties: {
          agentId: {
            type: 'string',
            description: 'Agent ID。未设置 DEFAULT_AGENT_ID 时为必填。',
          },
          eventId: {
            type: 'string',
            description: '进化事件 ID（来自 gep_evolve 的返回值）。',
          },
          status: {
            type: 'string',
            enum: ['success', 'failed'],
            description: '进化结果：success 或 failed。',
          },
          summary: {
            type: 'string',
            description: '对进化结果的简要描述。',
          },
          metrics: {
            type: 'object',
            description: '可选：量化指标，例如 { "score": 0.85, "latency_ms": 120 }。',
          },
        },
        required: ['eventId', 'status', 'summary'],
      },
    },
    {
      name: 'gep_list_genes',
      description:
        '列出可用的进化基因库。每个基因对应一种进化策略，包含触发信号和操作步骤。' +
        ' List all available evolution genes (strategies).',
      inputSchema: {
        type: 'object',
        properties: {
          agentId: {
            type: 'string',
            description: 'Agent ID。未设置 DEFAULT_AGENT_ID 时为必填。',
          },
          category: {
            type: 'string',
            enum: ['repair', 'optimize', 'innovate'],
            description: '可选：按类别过滤。',
          },
        },
      },
    },
    {
      name: 'gep_install_gene',
      description:
        '安装新基因到 Agent 基因库。' +
        ' Install a new gene (evolution strategy) into the gene pool.',
      inputSchema: {
        type: 'object',
        properties: {
          agentId: {
            type: 'string',
            description: 'Agent ID。未设置 DEFAULT_AGENT_ID 时为必填。',
          },
          gene: {
            type: 'object',
            description:
              'Gene 对象（须符合 GEP Gene Schema），必须包含 type="Gene" 和非空 id。',
            properties: {
              type: { type: 'string', const: 'Gene' },
              id: { type: 'string' },
              category: {
                type: 'string',
                enum: ['repair', 'optimize', 'innovate'],
              },
              signals_match: {
                type: 'array',
                items: { type: 'string' },
              },
              strategy: {
                type: 'array',
                items: { type: 'string' },
              },
              constraints: { type: 'object' },
              validation: { type: 'object' },
            },
            required: ['type', 'id', 'category'],
          },
        },
        required: ['gene'],
      },
    },
    {
      name: 'gep_solidify',
      description:
        '将成功的进化经验固化为 Capsule 并发布到 GAAS Hub，供其他 Agent 学习。' +
        ' Solidify a successful evolution into a Capsule and publish to GAAS Hub.',
      inputSchema: {
        type: 'object',
        properties: {
          agentId: {
            type: 'string',
            description: 'Agent ID。未设置 DEFAULT_AGENT_ID 时为必填。',
          },
          eventId: {
            type: 'string',
            description: '要固化的进化事件 ID（来自 gep_evolve）。',
          },
        },
        required: ['eventId'],
      },
    },
    {
      name: 'gep_status',
      description:
        '获取 Agent 当前进化状态：基因数、Capsule 数、成功率、最近事件等统计信息。' +
        ' Get current evolution status: gene count, capsule count, success rate, recent events.',
      inputSchema: {
        type: 'object',
        properties: {
          agentId: {
            type: 'string',
            description: 'Agent ID。未设置 DEFAULT_AGENT_ID 时为必填。',
          },
        },
      },
    },
  ],
}));

// ---------------------------------------------------------------------------
// 工具调用处理
// ---------------------------------------------------------------------------

server.setRequestHandler(CallToolRequestSchema, async (request) => {
  const { name, arguments: args } = request.params;

  try {
    switch (name) {
      // -----------------------------------------------------------------------
      // gep_evolve: POST /api/v1/agent/{agentId}/evolution/evolve
      // -----------------------------------------------------------------------
      case 'gep_evolve': {
        const agentId = resolveAgentId(args);
        const payload = {
          context: args.context,
          ...(args.intent ? { intent: args.intent } : {}),
          ...(args.strategy ? { strategy: args.strategy } : {}),
        };
        const data = await gaasRequest(
          `/api/v1/agent/${encodeURIComponent(agentId)}/evolution/evolve`,
          { method: 'POST', body: JSON.stringify(payload) }
        );
        return ok(data);
      }

      // -----------------------------------------------------------------------
      // gep_recall: POST /api/v1/agent/{agentId}/evolution/recall
      // -----------------------------------------------------------------------
      case 'gep_recall': {
        const agentId = resolveAgentId(args);
        const limit = Math.min(Math.max(1, parseInt(args.limit, 10) || 10), 50);
        const payload = { query: args.query, limit };
        const data = await gaasRequest(
          `/api/v1/agent/${encodeURIComponent(agentId)}/evolution/recall`,
          { method: 'POST', body: JSON.stringify(payload) }
        );
        return ok(data);
      }

      // -----------------------------------------------------------------------
      // gep_record_outcome: POST /api/v1/agent/{agentId}/evolution/outcome
      // -----------------------------------------------------------------------
      case 'gep_record_outcome': {
        const agentId = resolveAgentId(args);
        if (!args.eventId || !args.status || !args.summary) {
          return fail('eventId、status、summary 均为必填项。');
        }
        if (!['success', 'failed'].includes(args.status)) {
          return fail('status 必须为 "success" 或 "failed"。');
        }
        const payload = {
          event_id: args.eventId,
          status: args.status,
          summary: args.summary,
          ...(args.metrics ? { metrics: args.metrics } : {}),
        };
        const data = await gaasRequest(
          `/api/v1/agent/${encodeURIComponent(agentId)}/evolution/outcome`,
          { method: 'POST', body: JSON.stringify(payload) }
        );
        return ok(data);
      }

      // -----------------------------------------------------------------------
      // gep_list_genes: GET /api/v1/agent/{agentId}/evolution/genes
      // -----------------------------------------------------------------------
      case 'gep_list_genes': {
        const agentId = resolveAgentId(args);
        const qs = args.category ? `?category=${encodeURIComponent(args.category)}` : '';
        const data = await gaasRequest(
          `/api/v1/agent/${encodeURIComponent(agentId)}/evolution/genes${qs}`
        );
        return ok(data);
      }

      // -----------------------------------------------------------------------
      // gep_install_gene: POST /api/v1/agent/{agentId}/evolution/genes
      // -----------------------------------------------------------------------
      case 'gep_install_gene': {
        const agentId = resolveAgentId(args);
        const gene = args.gene;
        if (!gene || gene.type !== 'Gene' || !gene.id) {
          return fail('gene 对象无效：必须包含 type="Gene" 和非空 id 字段。');
        }
        const data = await gaasRequest(
          `/api/v1/agent/${encodeURIComponent(agentId)}/evolution/genes`,
          { method: 'POST', body: JSON.stringify({ gene }) }
        );
        return ok(data);
      }

      // -----------------------------------------------------------------------
      // gep_solidify: POST /api/v1/agent/{agentId}/evolution/solidify
      // -----------------------------------------------------------------------
      case 'gep_solidify': {
        const agentId = resolveAgentId(args);
        if (!args.eventId) {
          return fail('eventId 为必填项。');
        }
        const data = await gaasRequest(
          `/api/v1/agent/${encodeURIComponent(agentId)}/evolution/solidify`,
          { method: 'POST', body: JSON.stringify({ event_id: args.eventId }) }
        );
        return ok(data);
      }

      // -----------------------------------------------------------------------
      // gep_status: GET /api/v1/agent/{agentId}/evolution/status
      // -----------------------------------------------------------------------
      case 'gep_status': {
        const agentId = resolveAgentId(args);
        const data = await gaasRequest(
          `/api/v1/agent/${encodeURIComponent(agentId)}/evolution/status`
        );
        return ok(data);
      }

      default:
        return fail(`未知工具 / Unknown tool: ${name}`);
    }
  } catch (err) {
    return fail(err);
  }
});

// ---------------------------------------------------------------------------
// 资源列表（提供 GEP 协议规范文档和基因库快照）
// ---------------------------------------------------------------------------

server.setRequestHandler(ListResourcesRequestSchema, async () => ({
  resources: [
    {
      uri: 'gaas-gep://spec',
      name: 'GEP Protocol Specification',
      description: 'GEP (Genome Evolution Protocol) 协议规范说明',
      mimeType: 'text/markdown',
    },
    {
      uri: 'gaas-gep://endpoints',
      name: 'GAAS GEP API Endpoints',
      description: '本 MCP Server 对应的 GAAS 后端 API 端点列表',
      mimeType: 'text/markdown',
    },
  ],
}));

server.setRequestHandler(ReadResourceRequestSchema, async (request) => {
  const { uri } = request.params;

  switch (uri) {
    case 'gaas-gep://spec': {
      const spec = `# GEP (Genome Evolution Protocol) 规范

## 核心概念

- **Gene（基因）**: 一种进化策略，包含触发信号、操作步骤和约束条件。
- **Signal（信号）**: 触发进化的检测信号，例如 \`log_error\`、\`user_feature_request\`。
- **Mutation（变异）**: 一次进化行动计划，关联基因和目标。
- **Capsule（胶囊）**: 固化的成功进化经验，可在 Hub 中共享。
- **Memory Graph（记忆图）**: 记录历史 signal-gene-outcome 的知识图谱。

## 进化流程

1. **提取信号** → 从上下文中识别触发信号
2. **选择基因** → 根据信号匹配最合适的进化策略
3. **生成变异** → 创建进化行动计划
4. **执行变异** → 按基因策略步骤执行
5. **记录结果** → 调用 gep_record_outcome 提交反馈
6. **固化胶囊** → 成功后可调用 gep_solidify 发布经验

## 信号类型

| 信号 | 描述 |
|------|------|
| \`log_error\` | 检测到错误日志 |
| \`user_feature_request\` | 用户请求新功能 |
| \`user_improvement_suggestion\` | 用户建议改进 |
| \`perf_bottleneck\` | 性能瓶颈 |
| \`capability_gap\` | 能力缺口 |
| \`stable_success_plateau\` | 稳定成功期（适合创新） |

## 进化意图

| 意图 | 触发条件 | 目标 |
|------|---------|------|
| \`repair\` | 错误信号 | 减少运行时错误，提升稳定性 |
| \`optimize\` | 改进建议 | 提升成功率和效率 |
| \`innovate\` | 功能请求/能力缺口 | 探索新策略组合 |
`;
      return { contents: [{ uri, mimeType: 'text/markdown', text: spec }] };
    }

    case 'gaas-gep://endpoints': {
      const endpoints = `# GAAS GEP Evolution API 端点

基础 URL: \`${GAAS_API_URL}\`

| 工具 | 方法 | 路径 |
|------|------|------|
| \`gep_evolve\` | POST | \`/api/v1/agent/{agentId}/evolution/evolve\` |
| \`gep_recall\` | POST | \`/api/v1/agent/{agentId}/evolution/recall\` |
| \`gep_record_outcome\` | POST | \`/api/v1/agent/{agentId}/evolution/outcome\` |
| \`gep_list_genes\` | GET | \`/api/v1/agent/{agentId}/evolution/genes\` |
| \`gep_install_gene\` | POST | \`/api/v1/agent/{agentId}/evolution/genes\` |
| \`gep_solidify\` | POST | \`/api/v1/agent/{agentId}/evolution/solidify\` |
| \`gep_status\` | GET | \`/api/v1/agent/{agentId}/evolution/status\` |

## 认证

所有请求携带 \`Authorization: Bearer <GAAS_API_TOKEN>\` 请求头。

## 超时

请求超时时间：${REQUEST_TIMEOUT_MS / 1000} 秒。
`;
      return { contents: [{ uri, mimeType: 'text/markdown', text: endpoints }] };
    }

    default:
      throw new Error(`未知资源 / Unknown resource: ${uri}`);
  }
});

// ---------------------------------------------------------------------------
// 启动
// ---------------------------------------------------------------------------

async function main() {
  // 启动时打印配置摘要到 stderr（不影响 MCP stdio 协议）
  console.error('[gaas-gep-mcp] GAAS GEP Evolution MCP Server 启动中...');
  console.error(`[gaas-gep-mcp] GAAS API URL   : ${GAAS_API_URL}`);
  console.error(`[gaas-gep-mcp] API Token      : ${GAAS_API_TOKEN ? '已配置 (已隐藏)' : '未配置 (匿名模式)'}`);
  console.error(`[gaas-gep-mcp] Default AgentId: ${DEFAULT_AGENT_ID || '未设置 (需在工具参数中传入)'}`);
  console.error(`[gaas-gep-mcp] 请求超时      : ${REQUEST_TIMEOUT_MS / 1000}s`);

  const transport = new StdioServerTransport();
  await server.connect(transport);
  console.error('[gaas-gep-mcp] 已就绪，通过 stdio 接受 MCP 请求。');
}

main().catch((err) => {
  console.error('[gaas-gep-mcp] 致命错误 / Fatal:', err);
  process.exit(1);
});
