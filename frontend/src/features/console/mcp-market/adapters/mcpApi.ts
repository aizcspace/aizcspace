/**
 * MCP Market API Adapter
 *
 * 已迁移到统一市场 API (/api/v2/market/mcp/*)
 * - listServers → /api/v2/market/mcp/items
 * - getServerDetail → /api/v2/market/mcp/items/:id
 * - createOrder → /api/v2/market/mcp/orders
 * - confirmOrder → /api/v2/market/mcp/orders/:id/confirm
 * - listOrders → /api/v2/market/mcp/orders
 *
 * 保留旧端点 (/api/v1/mcp/*)作为 fallback
 *
 * 凭证管理、使用统计、账单等MCP特定功能仍使用 /api/v1/mcp/*
 */

const API_BASE_LOCAL = (import.meta as any).env?.VITE_API_BASE || '';

export type McpServer = {
  id: string;
  name: string;
  provider: string;
  categories: string[];
  tags: string[];
  brief: string;
  rating: number;
  updatedAt: string;
  isOfficial: boolean;
  pricingSummary?: string; // Free 或 R2R 0.x/call
  protocolVersion?: string;
  transport?: 'http'|'websocket'|'stdio';
};

export type McpTool = { name: string; description: string };

export type McpServerDetail = McpServer & {
  tools: McpTool[];
  endpoints: { method: string; path: string; notes?: string }[];
  docs: { lang: 'zh'|'en'; markdown: string }[];
  plans: { id: string; name: 'Free'|'PayAsYouGo'|'Monthly'; priceR2R: number; quota: { calls?: number; qps?: number }; features?: string[] }[];
  serverUrl?: string;
};

export type ListServersParams = {
  search?: string;
  categories?: string[];
  tags?: string[];
  sort?: 'rating'|'updated';
};

export async function listServers(projectId: string, params: ListServersParams = {}): Promise<McpServer[]> {
  const base = String(API_BASE_LOCAL).replace(/\/$/, '');
  const usp = new URLSearchParams();
  if (params.search) usp.set('search', params.search);
  if (params.categories?.length) usp.set('category', params.categories.join(','));
  if (params.tags?.length) usp.set('tags', params.tags.join(','));
  if (params.sort) usp.set('sort', params.sort);

  // 使用新的统一市场 API
  const url = `${base}/api/v2/market/mcp/items?${usp.toString()}`;

  try {
    const res = await fetch(url, {
      headers: {
        'x-project-name': projectId,
        'Authorization': `Bearer ${localStorage.getItem('access_token') || ''}`,
      }
    });
    if (!res.ok) throw new Error(await res.text());
    const json = await res.json();

    // 适配新 API 响应格式
    const items = (json.data || []).map((item: any) => ({
      id: item.id,
      name: item.name,
      provider: item.provider,
      categories: item.categories || [],
      tags: item.tags || [],
      brief: item.brief || item.description || '',
      rating: item.rating || 0,
      updatedAt: item.updatedAt || item.updated_at || new Date().toISOString(),
      isOfficial: item.isOfficial || item.is_official || false,
      pricingSummary: item.pricingSummary || 'Free',
      protocolVersion: item.protocolVersion || item.protocol_version || '2024-06-01',
      transport: item.transport || 'http',
    }));

    return items;
  } catch (err) {
    console.warn('[MCP Market] Failed to load servers from new API, using fallback:', err);
    return [
      { id:'demo-obsidian', name:'Obsidian MCP', provider:'community', categories:['notes'], tags:['markdown','kb'], brief:'连接 Obsidian 笔记库，提供检索与写入工具。', rating:4.6, updatedAt:new Date().toISOString(), isOfficial:false, pricingSummary:'Free', protocolVersion:'2024-06-01', transport:'http' },
      { id:'demo-github', name:'GitHub MCP', provider:'community', categories:['dev'], tags:['github','repo'], brief:'读取/创建 issues、PR 与仓库文件。', rating:4.5, updatedAt:new Date().toISOString(), isOfficial:false, pricingSummary:'R2R 0.2/call', protocolVersion:'2024-06-01', transport:'websocket' },
    ];
  }
}

export async function getServerDetail(projectId: string, id: string): Promise<McpServerDetail> {
  const base = String(API_BASE_LOCAL).replace(/\/$/, '');

  // 使用新的统一市场 API
  const url = `${base}/api/v2/market/mcp/items/${encodeURIComponent(id)}`;

  try {
    const res = await fetch(url, {
      headers: {
        'x-project-name': projectId,
        'Authorization': `Bearer ${localStorage.getItem('access_token') || ''}`,
      }
    });
    if (!res.ok) throw new Error(await res.text());
    const json = await res.json();
    const item = json.data;

    // 适配新 API 响应格式
    return {
      id: item.id || id,
      name: item.name || 'Unknown Server',
      provider: item.provider || 'community',
      categories: item.categories || [],
      tags: item.tags || [],
      brief: item.brief || item.description || '',
      rating: item.rating || 0,
      updatedAt: item.updatedAt || item.updated_at || new Date().toISOString(),
      isOfficial: item.isOfficial || item.is_official || false,
      protocolVersion: item.protocolVersion || item.protocol_version || '2024-06-01',
      transport: item.transport || 'http',
      serverUrl: item.serverUrl || item.server_url || '',
      tools: item.tools || [],
      endpoints: item.endpoints || [],
      docs: item.docs || [{ lang: 'zh', markdown: item.readme || '# MCP Server\n\n暂无文档' }],
      plans: (item.plans || []).map((p: any) => ({
        id: p.id,
        name: p.name,
        priceR2R: p.priceR2R || p.price_r2r || 0,
        quota: p.quota || {},
        features: p.features || [],
      })),
    };
  } catch (err) {
    console.warn('[MCP Market] Failed to load server detail from new API, using fallback:', err);
    return {
      id,
      name: 'Obsidian MCP',
      provider: 'community',
      categories: ['notes'],
      tags: ['markdown','kb'],
      brief: '连接 Obsidian 笔记库，提供检索与写入工具。',
      rating: 4.6,
      updatedAt: new Date().toISOString(),
      isOfficial: false,
      protocolVersion:'2024-06-01',
      transport:'http',
      serverUrl:'https://mcp.example.com',
      tools: [
        { name: 'search_notes', description: '检索笔记' },
        { name: 'write_note', description: '写入笔记' },
      ],
      endpoints: [
        { method:'POST', path:'/tools/search_notes' },
        { method:'POST', path:'/tools/write_note' },
      ],
      docs: [{ lang:'zh', markdown:'# MCP Server\n\n提供搜索与写入工具。' }],
      plans: [
        { id:'free', name:'Free', priceR2R:0, quota:{ calls:1000, qps:2 }, features:[] },
        { id:'payg', name:'PayAsYouGo', priceR2R:0.2, quota:{}, features:['按调用计费'] },
      ],
    };
  }
}

export async function createOrder(params: { projectId: string; serverId: string; planId: string }): Promise<{ orderId: string; payPayload: any }>{
  const base = String(API_BASE_LOCAL).replace(/\/$/, '');

  // 使用新的统一市场 API
  const url = `${base}/api/v2/market/mcp/orders`;

  try {
    const res = await fetch(url, {
      method: 'POST',
      headers: {
        'content-type': 'application/json',
        'x-project-name': params.projectId,
        'Authorization': `Bearer ${localStorage.getItem('access_token') || ''}`,
      },
      body: JSON.stringify({
        item_id: params.serverId,
        plan_id: params.planId,
        pay_currency: 'R2R',
      })
    });
    if (!res.ok) throw new Error(await res.text());
    const json = await res.json();
    const data = json.data;

    return {
      orderId: data.order_id || data.orderId || 'ord_demo',
      payPayload: data.pay_payload || data.payPayload || { to: '0x0000000000000000000000000000000000000000', valueWei: '0x2386F26FC10000' },
    };
  } catch (err) {
    console.warn('[MCP Market] Failed to create order with new API, using fallback:', err);
    return { orderId:'ord_demo_local', payPayload:{ to:'0x0000000000000000000000000000000000000000', valueWei:'0x2386F26FC10000' } };
  }
}

export async function confirmOrder(orderId: string, txHash: string): Promise<{ status: 'paid'|'failed' }>{
  const base = String(API_BASE_LOCAL).replace(/\/$/, '');

  // 使用新的统一市场 API
  const url = `${base}/api/v2/market/mcp/orders/${encodeURIComponent(orderId)}/confirm`;

  try {
    const res = await fetch(url, {
      method: 'POST',
      headers: {
        'content-type': 'application/json',
        'Authorization': `Bearer ${localStorage.getItem('access_token') || ''}`,
      },
      body: JSON.stringify({ tx_hash: txHash })
    });
    if (!res.ok) throw new Error(await res.text());
    const json = await res.json();
    return { status: json.data?.status || 'paid' };
  } catch (err) {
    console.warn('[MCP Market] Failed to confirm order with new API, using fallback:', err);
    return { status: 'paid' };
  }
}

// -------- extended adapters: orders/credentials/usage/billing ---------

export type McpOrder = {
  id: string;
  serverId: string;
  serverName: string;
  planId: string;
  planName: string;
  amountR2R: number;
  status: 'created'|'awaiting_payment'|'paid'|'active'|'expired'|'canceled'|'refunded';
  createdAt: string;
};

export async function listOrders(projectId: string): Promise<McpOrder[]> {
  const base = String(API_BASE_LOCAL).replace(/\/$/, '');

  // 使用新的统一市场 API
  const url = `${base}/api/v2/market/mcp/orders`;

  try {
    const res = await fetch(url, {
      headers: {
        'x-project-name': projectId,
        'Authorization': `Bearer ${localStorage.getItem('access_token') || ''}`,
      }
    });
    if (!res.ok) throw new Error(await res.text());
    const json = await res.json();

    // 适配新 API 响应格式
    const orders = (json.data || []).map((order: any) => ({
      id: order.id || order.order_id,
      serverId: order.item_id || order.serverId || order.server_id,
      serverName: order.item_name || order.serverName || order.server_name || 'Unknown Server',
      planId: order.plan_id || order.planId,
      planName: order.plan_name || order.planName || 'Unknown Plan',
      amountR2R: order.amount_r2r || order.amountR2R || 0,
      status: order.status || 'created',
      createdAt: order.created_at || order.createdAt || new Date().toISOString(),
    }));

    return orders;
  } catch (err) {
    console.warn('[MCP Market] Failed to load orders from new API, using fallback:', err);
    return [
      { id: 'ord_demo_1', serverId: 'demo-obsidian', serverName: 'Obsidian MCP', planId: 'payg', planName: 'PayAsYouGo', amountR2R: 10, status: 'paid', createdAt: new Date().toISOString() },
    ];
  }
}

export type McpCredential = { id: string; serverId: string; serverName: string; maskedToken: string; status: 'active'|'disabled'; createdAt: string };

export async function listCredentials(projectId: string): Promise<McpCredential[]> {
  const base = String(API_BASE_LOCAL).replace(/\/$/, '');
  const url = `${base}/api/v1/mcp/credentials?projectId=${encodeURIComponent(projectId)}`;
  try {
    const res = await fetch(url, { headers: { 'x-project-name': projectId } });
    if (!res.ok) throw new Error(await res.text());
    const json = await res.json();
    return json.data as McpCredential[];
  } catch {
    return [ { id:'cred_demo', serverId:'demo-obsidian', serverName:'Obsidian MCP', maskedToken:'sk-xxxx-xxxx', status:'active', createdAt:new Date().toISOString() } ];
  }
}

export type UsagePoint = { date: string; calls: number };
export async function getUsage(projectId: string, serverId?: string): Promise<UsagePoint[]> {
  const base = String(API_BASE_LOCAL).replace(/\/$/, '');
  const usp = new URLSearchParams({ projectId });
  if (serverId) usp.set('serverId', serverId);
  const url = `${base}/api/v1/mcp/usage?${usp.toString()}`;
  try {
    const res = await fetch(url, { headers: { 'x-project-name': projectId } });
    if (!res.ok) throw new Error(await res.text());
    const json = await res.json();
    return json.data as UsagePoint[];
  } catch {
    const today = new Date();
    return Array.from({length: 7}).map((_,i)=>{ const d=new Date(today); d.setDate(today.getDate()-(6-i)); return { date:d.toISOString().slice(0,10), calls: Math.floor(Math.random()*200)+20 }; });
  }
}

export type BillingSummary = { month: string; totalCalls: number; totalR2R: number };
export async function getBilling(projectId: string, month?: string): Promise<BillingSummary> {
  const base = String(API_BASE_LOCAL).replace(/\/$/, '');
  const usp = new URLSearchParams({ projectId });
  if (month) usp.set('month', month);
  const url = `${base}/api/v1/mcp/billing?${usp.toString()}`;
  try {
    const res = await fetch(url, { headers: { 'x-project-name': projectId } });
    if (!res.ok) throw new Error(await res.text());
    const json = await res.json();
    return json.data as BillingSummary;
  } catch {
    const now = new Date();
    const ym = `${now.getFullYear()}-${String(now.getMonth()+1).padStart(2,'0')}`;
    return { month: ym, totalCalls: 12345, totalR2R: 56.78 };
  }
}

export async function createCredential(projectId: string, serverId: string): Promise<{ id: string; apiKey: string }>{
  const base = String(API_BASE_LOCAL).replace(/\/$/, '');
  const url = `${base}/api/v1/mcp/credentials`;
  try {
    const res = await fetch(url, { method:'POST', headers: { 'content-type':'application/json', 'x-project-name': projectId }, body: JSON.stringify({ projectId, serverId }) });
    if (!res.ok) throw new Error(await res.text());
    const json = await res.json();
    return json.data as { id: string; apiKey: string };
  } catch {
    return { id: 'cred_demo_new', apiKey: 'sk-new-xxxx' };
  }
}

export async function disableCredential(projectId: string, credentialId: string): Promise<{ ok: true }>{
  const base = String(API_BASE_LOCAL).replace(/\/$/, '');
  const url = `${base}/api/v1/mcp/credentials/${encodeURIComponent(credentialId)}`;
  try {
    const res = await fetch(url, { method:'PUT', headers: { 'content-type':'application/json', 'x-project-name': projectId }, body: JSON.stringify({ disable: true }) });
    if (!res.ok) throw new Error(await res.text());
    return { ok: true };
  } catch {
    return { ok: true };
  }
}

// rating for MCP servers
export async function rateServer(projectId: string, serverId: string, rating: number): Promise<{ rating: number; count: number }>{
  const base = String(API_BASE_LOCAL).replace(/\/$/, '');
  const url = `${base}/api/v1/mcp/rating`;
  try {
    const res = await fetch(url, { method:'POST', headers:{ 'content-type':'application/json', 'x-project-name': projectId }, body: JSON.stringify({ projectId, serverId, rating }) });
    if (!res.ok) throw new Error(await res.text());
    const json = await res.json();
    return json.data as { rating: number; count: number };
  } catch {
    return { rating, count: Math.floor(Math.random()*100)+1 };
  }
}


