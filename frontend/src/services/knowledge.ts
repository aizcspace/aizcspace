import { apiClient } from './api';

/**
 * 知识库服务 - 统一封装，确保项目隔离
 */

// 统一错误处理
class KnowledgeApiError extends Error {
  constructor(
    message: string,
    public code?: string,
    public statusCode?: number,
    public details?: any
  ) {
    super(message);
    this.name = 'KnowledgeApiError';
  }
}

function handleApiError(error: any, context: string): never {
  const errorMsg = error?.response?.data?.message || error?.message || '未知错误';
  const statusCode = error?.response?.status;
  const errorCode = error?.response?.data?.code || error?.code;

  console.error(`[knowledge.ts] ${context}:`, {
    message: errorMsg,
    statusCode,
    errorCode,
    details: error?.response?.data,
    stack: error?.stack
  });

  throw new KnowledgeApiError(errorMsg, errorCode, statusCode, error?.response?.data);
}

export interface Document {
  id: string;
  title?: string;
  filename?: string;
  fileType?: string;
  fileSize?: number;
  createdAt?: string;
  updatedAt?: string;
  metadata?: Record<string, any>;
}

export interface DocumentsListResponse {
  rows?: Document[];
  pagination?: {
    current_page?: number;
    next_page?: number;
    num_pages?: number;
    total?: number;
  };
}

export interface SearchRequest {
  query: string;
  search_mode?: 'basic' | 'advanced' | 'custom';
  search_settings?: {
    limit?: number;
    use_hybrid_search?: boolean;
    hybrid_settings?: {
      full_text_weight?: number;
      semantic_weight?: number;
      full_text_limit?: number;
      rrf_k?: number;
    };
    filters?: Record<string, any>;
  };
}

export interface SearchResponse {
  results?: Array<{
    document_id?: string;
    score?: number;
    text?: string;
    metadata?: Record<string, any>;
  }>;
}

export interface RAGRequest extends SearchRequest {
  rag_generation_config?: {
    model?: string;
    temperature?: number;
    max_tokens?: number;
    stream?: boolean;
  };
  include_title_if_available?: boolean;
  include_web_search?: boolean;
}

export interface RAGResponse {
  answer?: string;
  sources?: Array<{
    document_id?: string;
    text?: string;
    score?: number;
  }>;
}

export interface KnowledgeServiceOptions {
  project_id?: string;
  collection_id?: string;
}

function buildParams(options?: KnowledgeServiceOptions): Record<string, any> {
  const params: Record<string, any> = {};
  if (options?.project_id) {
    params.project_id = options.project_id;
  }
  return params;
}

/**
 * 获取文档列表
 */
// 获取文档统计
export async function getDocumentsStats() {
  const { apiClient } = await import('./api-simple');
  const data = await apiClient.get<any>('/v2/knowledge/documents/stats');
  return data?.data || {
    total: 0,
    recentDocuments: []
  };
}

export async function listDocuments(
  page: number = 1,
  perPage: number = 20,
  options?: KnowledgeServiceOptions,
): Promise<DocumentsListResponse> {
  try {
    const params = {
      page,
      per_page: perPage,
      ...buildParams(options),
    };
    const { data } = await apiClient.get<DocumentsListResponse>('/v2/knowledge/documents', params);
    return data;
  } catch (error: any) {
    handleApiError(error, `listDocuments(page=${page}, perPage=${perPage})`);
  }
}

/**
 * 获取文档详情
 */
export async function getDocument(id: string, options?: KnowledgeServiceOptions): Promise<Document> {
  const params = buildParams(options);
  const { data } = await apiClient.get<Document>(
    `/v2/knowledge/documents/${encodeURIComponent(id)}`,
    params,
  );
  return data;
}

/**
 * 上传文档
 */
export async function uploadDocument(
  file: File,
  fields?: Record<string, any>,
  options?: KnowledgeServiceOptions,
): Promise<Document> {
  const form = new FormData();
  form.append('file', file);
  if (fields) {
    Object.entries(fields).forEach(([k, v]) => {
      form.append(k, typeof v === 'string' ? v : JSON.stringify(v));
    });
  }

  const params = buildParams(options);
  const { data } = await apiClient.request<Document>({
    method: 'POST',
    url: '/v2/knowledge/documents/upload',
    data: form,
    params,
    headers: {
      'Idempotency-Key': (crypto as any).randomUUID?.() || `${Date.now()}-${Math.random()}`,
    },
  });
  return data;
}

/**
 * 下载文档
 */
export async function downloadDocument(id: string, options?: KnowledgeServiceOptions): Promise<Blob> {
  const params = buildParams(options);
  const queryString = new URLSearchParams(
    Object.entries(params).reduce<Record<string, string>>((acc, [k, v]) => {
      if (v !== undefined && v !== null) acc[k] = String(v);
      return acc;
    }, {}),
  ).toString();

  const url = `/v2/knowledge/documents/${encodeURIComponent(id)}/download${
    queryString ? `?${queryString}` : ''
  }`;

  const baseURL = (apiClient as any).baseURL || '/api';
  const fullUrl = `${baseURL}${url}`;

  const resp = await fetch(fullUrl, {
    headers: (apiClient as any).getHeaders?.() || {},
  });

  if (!resp.ok) {
    throw new Error(`HTTP ${resp.status}: ${resp.statusText}`);
  }

  return await resp.blob();
}

/**
 * 删除文档
 */
export async function deleteDocument(id: string, options?: KnowledgeServiceOptions): Promise<void> {
  const params = buildParams(options);
  const queryString = new URLSearchParams(
    Object.entries(params).reduce<Record<string, string>>((acc, [k, v]) => {
      if (v !== undefined && v !== null) acc[k] = String(v);
      return acc;
    }, {}),
  ).toString();

  const url = `/v2/knowledge/documents/${encodeURIComponent(id)}${
    queryString ? `?${queryString}` : ''
  }`;
  await apiClient.delete(url);
}

/**
 * 搜索知识库
 */
export async function searchKnowledge(
  request: SearchRequest,
  options?: KnowledgeServiceOptions,
): Promise<SearchResponse> {
  const params = buildParams(options);
  const { data } = await apiClient.request<SearchResponse>({
    method: 'POST',
    url: '/v2/knowledge/search',
    data: request,
    params,
  });
  return data;
}

/**
 * RAG 生成
 */
export async function generateRAG(
  request: RAGRequest,
  options?: KnowledgeServiceOptions,
): Promise<RAGResponse> {
  const params = buildParams(options);
  const { data } = await apiClient.request<RAGResponse>({
    method: 'POST',
    url: '/v2/knowledge/rag',
    data: request,
    params,
  });
  return data;
}

// 向后兼容的导出（使用旧名称）
export const r2rSearch = searchKnowledge;
export const r2rRag = generateRAG;

// ========== 命名空间管理 ==========

export interface Namespace {
  name: string;
  documentCount: number;
  projectId?: string;
  projectName?: string;
}

export async function listNamespaces(
  options?: KnowledgeServiceOptions,
): Promise<{ namespaces: Namespace[] }> {
  try {
    const params = buildParams(options);
    const { data } = await apiClient.get<{ namespaces: Namespace[] }>(
      '/v2/knowledge/namespaces',
      params,
    );
    return data;
  } catch (error: any) {
    handleApiError(error, 'listNamespaces');
  }
}

export async function deleteNamespace(
  name: string,
  options?: KnowledgeServiceOptions,
): Promise<{ success: boolean; deletedCount: number }> {
  const params = buildParams(options);
  const { data } = await apiClient.request<{ success: boolean; deletedCount: number }>({
    method: 'DELETE',
    url: `/v2/knowledge/namespaces/${encodeURIComponent(name)}`,
    params,
  });
  return data;
}

// ========== 导出功能 ==========

export async function exportDocumentsCSV(
  namespace?: string,
  options?: KnowledgeServiceOptions,
): Promise<Blob> {
  const params = {
    format: 'csv',
    ...(namespace && { namespace }),
    ...buildParams(options),
  };

  const queryString = new URLSearchParams(
    Object.entries(params).reduce<Record<string, string>>((acc, [k, v]) => {
      if (v !== undefined && v !== null) acc[k] = String(v);
      return acc;
    }, {}),
  ).toString();

  const url = `/v2/knowledge/export?${queryString}`;
  const baseURL = (apiClient as any).baseURL || '/api';
  const fullUrl = `${baseURL}${url}`;

  const resp = await fetch(fullUrl, {
    headers: (apiClient as any).getHeaders?.() || {},
  });

  if (!resp.ok) {
    throw new Error(`HTTP ${resp.status}: ${resp.statusText}`);
  }

  return await resp.blob();
}

export async function exportDocumentsJSON(
  namespace?: string,
  options?: KnowledgeServiceOptions,
): Promise<Document[]> {
  const params = {
    format: 'json',
    ...(namespace && { namespace }),
    ...buildParams(options),
  };

  const { data } = await apiClient.get<Document[]>('/v2/knowledge/export', params);
  return data;
}

export async function exportDocumentsZIP(
  documentIds: string[],
  options?: KnowledgeServiceOptions,
): Promise<Blob> {
  const params = {
    document_ids: documentIds.join(','),
    ...buildParams(options),
  };

  const queryString = new URLSearchParams(
    Object.entries(params).reduce<Record<string, string>>((acc, [k, v]) => {
      if (v !== undefined && v !== null) acc[k] = String(v);
      return acc;
    }, {}),
  ).toString();

  const url = `/v2/knowledge/export/zip?${queryString}`;
  const baseURL = (apiClient as any).baseURL || '/api';
  const fullUrl = `${baseURL}${url}`;

  const resp = await fetch(fullUrl, {
    headers: (apiClient as any).getHeaders?.() || {},
  });

  if (!resp.ok) {
    throw new Error(`HTTP ${resp.status}: ${resp.statusText}`);
  }

  return await resp.blob();
}

