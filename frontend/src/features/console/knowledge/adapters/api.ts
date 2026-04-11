// 统一 API 适配（向量投影、后续可扩展至 KB/任务/图谱等）

export type ProjectionPoint = {
  id: string;
  x: number;
  y: number;
  colorKey?: string;
  size?: number;
  meta?: Record<string, any>;
};

export type VectorProjectionResponse = {
  points: ProjectionPoint[];
  stats?: Record<string, any>;
  version?: Record<string, any>;
};

export type GetVectorProjectionParams = {
  collectionId: string;
  method?: 'umap' | 'tsne';
  n?: number;
  seed?: number;
};

const API_BASE = (import.meta as any).env?.VITE_API_BASE || '';

async function safeJson(res: Response) {
  const text = await res.text();
  try {
    return JSON.parse(text);
  } catch {
    return text as any;
  }
}

function buildHeaders(projectId?: string): HeadersInit {
  const headers: Record<string, string> = {};
  if (projectId) headers['x-project-name'] = projectId;
  return headers;
}

export async function getVectorProjection(params: GetVectorProjectionParams & { projectId?: string }): Promise<VectorProjectionResponse> {
  const base = String(API_BASE).replace(/\/$/, '');
  const url = new URL(`${base}/api/v1/vector/projection`, base.startsWith('http') ? base : window.location.origin);
  if (params.collectionId) url.searchParams.set('collectionId', params.collectionId);
  if (params.method) url.searchParams.set('method', params.method);
  if (params.n != null) url.searchParams.set('n', String(params.n));
  if (params.seed != null) url.searchParams.set('seed', String(params.seed));
  if (params.projectId) url.searchParams.set('projectId', params.projectId);

  try {
    const res = await fetch(url.toString(), { method: 'GET', headers: buildHeaders(params.projectId) });
    if (!res.ok) throw new Error(`HTTP ${res.status}`);
    const data = await safeJson(res);
    // 粗校验
    if (!data || !Array.isArray(data.points)) throw new Error('Invalid response');
    return data as VectorProjectionResponse;
  } catch (err) {
    // 回退到 Mock，便于无后端时联调 UI
    const n = params.n ?? 1200;
    const points: ProjectionPoint[] = Array.from({ length: n }).map((_, i) => {
      // 简单两个高斯簇
      const isZh = i % 2 === 0;
      const cx = isZh ? -1.2 : 1.1;
      const cy = isZh ? 0.8 : -0.7;
      const x = cx + randn() * 0.4;
      const y = cy + randn() * 0.4;
      return {
        id: `p_${i}`,
        x,
        y,
        colorKey: isZh ? 'lang:zh' : 'lang:en',
        size: 0.5 + Math.random() * 0.8,
        meta: { docId: `d${Math.ceil(Math.random() * 1000)}`, chunk: Math.floor(Math.random() * 12), lang: isZh ? 'zh' : 'en', source: Math.random() > 0.3 ? 'repo' : 'url', len: Math.floor(128 + Math.random() * 1200) },
      };
    });
    return { points, stats: { sampled: n, dim: 1536, metric: 'cosine' }, version: { collectionId: params.collectionId, buildId: 'mock', createdAt: new Date().toISOString() } };
  }
}

function randn() {
  // Box–Muller transform
  let u = 0, v = 0;
  while (u === 0) u = Math.random();
  while (v === 0) v = Math.random();
  return Math.sqrt(-2.0 * Math.log(u)) * Math.cos(2.0 * Math.PI * v);
}

// 预留：后续在此扩展 KB、任务、图谱相关 API 函数

export function getJobsStreamURL(projectId: string) {
  const base = String(API_BASE).replace(/\/$/, '');
  const qs = `projectId=${encodeURIComponent(projectId || 'default')}`;
  return `${base}/api/v1/index-jobs/stream?${qs}`;
}

export type GraphSnapshot = { nodes: Array<{ id: string; type: string; label?: string }>; edges: Array<{ s: string; t: string; type: string }>; metrics: Record<string, number> };

export async function getGraphSnapshot(params?: { snapshotId?: string; sample?: number; projectId?: string }): Promise<GraphSnapshot> {
  const base = String(API_BASE).replace(/\/$/, '');
  const url = new URL(`${base}/api/v1/graph/snapshot`, base.startsWith('http') ? base : window.location.origin);
  if (params?.snapshotId) url.searchParams.set('snapshotId', params.snapshotId);
  if (params?.sample != null) url.searchParams.set('sample', String(params.sample));
  if (params?.projectId) url.searchParams.set('projectId', params.projectId);
  try {
    const res = await fetch(url.toString(), { method: 'GET', headers: buildHeaders(params?.projectId) });
    if (!res.ok) throw new Error(`HTTP ${res.status}`);
    const data = await safeJson(res);
    if (!data?.nodes || !data?.edges) throw new Error('Invalid graph snapshot');
    return data as GraphSnapshot;
  } catch {
    // Mock 回退
    return {
      nodes: [
        { id: 'e1', type: 'class', label: 'UserService' },
        { id: 'e2', type: 'function', label: 'getUser' },
        { id: 'e3', type: 'class', label: 'Repo' },
      ],
      edges: [
        { s: 'e1', t: 'e2', type: 'calls' },
        { s: 'e1', t: 'e3', type: 'depends_on' },
      ],
      metrics: { nodes: 12000, edges: 58000, avgDegree: 4.6, communities: 120 },
    };
  }
}

// 知识库相关
export type KnowledgeBase = { id: string; name: string; tags: string[]; visibility: 'private'|'public'; vectorDim: number; docCount: number; indexStatus: string; updatedAt: string };

export async function listKnowledgeBases(params?: { search?: string; projectId?: string }): Promise<KnowledgeBase[]> {
  const base = String(API_BASE).replace(/\/$/, '');
  const url = new URL(`${base}/api/v1/knowledge/bases`, base.startsWith('http') ? base : window.location.origin);
  if (params?.search) url.searchParams.set('search', params.search);
  if (params?.projectId) url.searchParams.set('projectId', params.projectId);
  try {
    const res = await fetch(url.toString(), { method: 'GET', headers: buildHeaders(params?.projectId) });
    if (!res.ok) throw new Error(`HTTP ${res.status}`);
    const data = await safeJson(res);
    if (!Array.isArray(data)) throw new Error('Invalid KB list');
    return data as KnowledgeBase[];
  } catch {
    // Mock 回退
    return [
      { id:'kb-1', name:'产品文档', tags:['docs','zh'], vectorDim:1536, docCount:128, indexStatus:'ready', visibility:'private', updatedAt:new Date().toISOString().slice(0,10) },
      { id:'kb-2', name:'技术博客', tags:['blog','en'], vectorDim:768, docCount:342, indexStatus:'indexing', visibility:'public', updatedAt:new Date(Date.now()-6.48e7).toISOString().slice(0,10) },
    ];
  }
}

export async function reindexKnowledgeBase(kbId: string, projectId?: string): Promise<{ ok: true }>{
  const base = String(API_BASE).replace(/\/$/, '');
  const url = new URL(`${base}/api/v1/knowledge/bases/${encodeURIComponent(kbId)}/reindex`, base.startsWith('http') ? base : window.location.origin);
  const res = await fetch(url.toString(), { method: 'POST', headers: buildHeaders(projectId) });
  if (!res.ok) throw new Error(`HTTP ${res.status}`);
  return { ok: true };
}

// 上传/抓取（演示：返回 jobId）
export async function ingestUpload(files: File[], options?: Record<string, any>, projectId?: string): Promise<{ jobId: string }>{
  const base = String(API_BASE).replace(/\/$/, '');
  const url = new URL(`${base}/api/v1/ingest/upload`, base.startsWith('http') ? base : window.location.origin);
  const form = new FormData();
  files.forEach(f => form.append('files', f));
  if (options) form.append('options', JSON.stringify(options));
  try {
    const res = await fetch(url.toString(), { method: 'POST', body: form, headers: buildHeaders(projectId) });
    if (!res.ok) throw new Error(`HTTP ${res.status}`);
    const data = await safeJson(res);
    if (!data?.jobId) throw new Error('Invalid response');
    return data as { jobId: string };
  } catch {
    return { jobId: `job_${Date.now()}` };
  }
}

export async function ingestFetch(urls: string[], options?: Record<string, any>, projectId?: string): Promise<{ jobId: string }>{
  const base = String(API_BASE).replace(/\/$/, '');
  const url = new URL(`${base}/api/v1/ingest/fetch`, base.startsWith('http') ? base : window.location.origin);
  try {
    const headers: HeadersInit = { 'Content-Type': 'application/json', ...buildHeaders(projectId) };
    const res = await fetch(url.toString(), { method: 'POST', headers, body: JSON.stringify({ urls, options }) });
    if (!res.ok) throw new Error(`HTTP ${res.status}`);
    const data = await safeJson(res);
    if (!data?.jobId) throw new Error('Invalid response');
    return data as { jobId: string };
  } catch {
    return { jobId: `job_${Date.now()}` };
  }
}

