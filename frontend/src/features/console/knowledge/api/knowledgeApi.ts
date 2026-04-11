/**
 * Knowledge Base API - 知识库管理
 * Base URL: /api/v1/knowledge-bases
 */

import { apiClient } from '@/services/api';

// Helper to get user ID for development
function getUserId(): string {
  // Try to get from localStorage auth data
  try {
    const r2rAuth = localStorage.getItem('r2r_auth');
    if (r2rAuth) {
      const parsed = JSON.parse(r2rAuth);
      return parsed?.user?.id || parsed?.user?.email || 'dev-user';
    }
  } catch {}

  // Fallback to a default dev user
  return 'dev-user-' + Date.now();
}

// Headers with user ID for Knowledge API
function getKnowledgeHeaders(): Record<string, string> {
  return {
    'X-User-ID': getUserId(),
  };
}

// Types
export interface KnowledgeBase {
  id: string;
  name: string;
  description: string;
  user_id: string;
  project_id?: string;
  status: 'active' | 'inactive' | 'indexing' | 'error';
  config: KBConfig;
  stats: KBStats;
  created_at: string;
  updated_at: string;
}

export interface KBConfig {
  embedding_model: string;
  chunk_size: number;
  chunk_overlap: number;
  retrieval_top_k: number;
  similarity_threshold: number;
  rerank_enabled: boolean;
  rerank_model?: string;
  vector_db: string;
}

export interface KBStats {
  document_count: number;
  chunk_count: number;
  total_tokens: number;
  storage_size: number;
  last_indexed_at?: string;
}

export interface Document {
  id: string;
  knowledge_base_id: string;
  name: string;
  type: 'pdf' | 'word' | 'markdown' | 'text' | 'html' | 'code';
  status: 'pending' | 'processing' | 'indexed' | 'failed';
  source_url?: string;
  storage_key: string;
  size: number;
  content_type: string;
  metadata: DocMetadata;
  chunk_count: number;
  indexed_at?: string;
  error_message?: string;
  created_at: string;
  updated_at: string;
}

export interface DocMetadata {
  title?: string;
  author?: string;
  description?: string;
  tags?: string[];
  language?: string;
  page_count?: number;
}

export interface SearchResult {
  chunk_id: string;
  document_id: string;
  document_name: string;
  content: string;
  score: number;
  position: number;
  metadata: {
    start_char: number;
    end_char: number;
    page_number?: number;
    section?: string;
    headings?: string[];
  };
}

export interface SearchResponse {
  results: SearchResult[];
  total: number;
  query: string;
  latency_ms: number;
}

// Request types
export interface CreateKBRequest {
  name: string;
  description?: string;
  project_id?: string;
  config?: Partial<KBConfig>;
}

export interface UpdateKBRequest {
  name?: string;
  description?: string;
  status?: 'active' | 'inactive' | 'indexing' | 'error';
  config?: Partial<KBConfig>;
}

export interface SearchRequest {
  knowledge_base_id: string;
  query: string;
  top_k?: number;
  similarity_threshold?: number;
  rerank?: boolean;
  filters?: Record<string, unknown>;
}

// API base path for v1
const API_BASE = '/v1';

// API Response wrapper type
interface ApiResponse<T> {
  code: number;
  data: T;
  meta?: { page: number; limit: number; total: number; totalPages: number };
  message?: string;
}

// Knowledge Base APIs
export async function fetchKnowledgeBases(params?: { page?: number; limit?: number }): Promise<{
  items: KnowledgeBase[];
  page: number;
  limit: number;
  total: number;
  totalPages: number;
}> {
  const response = await apiClient.get<ApiResponse<KnowledgeBase[]>>(
    `${API_BASE}/knowledge-bases`,
    params,
    { headers: getKnowledgeHeaders() }
  );
  const { data, meta } = response.data;
  return {
    items: data,
    page: meta?.page || 1,
    limit: meta?.limit || 20,
    total: meta?.total || 0,
    totalPages: meta?.totalPages || 0,
  };
}

export async function fetchKnowledgeBase(id: string): Promise<KnowledgeBase> {
  const response = await apiClient.get<ApiResponse<KnowledgeBase>>(
    `${API_BASE}/knowledge-bases/${id}`,
    undefined,
    { headers: getKnowledgeHeaders() }
  );
  return response.data.data;
}

export async function createKnowledgeBase(data: CreateKBRequest): Promise<KnowledgeBase> {
  const response = await apiClient.post<ApiResponse<KnowledgeBase>>(
    `${API_BASE}/knowledge-bases`,
    data,
    { headers: getKnowledgeHeaders() }
  );
  return response.data.data;
}

export async function updateKnowledgeBase(id: string, data: UpdateKBRequest): Promise<KnowledgeBase> {
  const response = await apiClient.put<ApiResponse<KnowledgeBase>>(
    `${API_BASE}/knowledge-bases/${id}`,
    data,
    { headers: getKnowledgeHeaders() }
  );
  return response.data.data;
}

export async function deleteKnowledgeBase(id: string): Promise<void> {
  await apiClient.delete<ApiResponse<void>>(
    `${API_BASE}/knowledge-bases/${id}`,
    { headers: getKnowledgeHeaders() }
  );
}

// Document APIs
export async function uploadDocument(
  kbId: string,
  file: File,
  metadata?: Partial<DocMetadata>
): Promise<Document> {
  const formData = new FormData();
  formData.append('file', file);
  if (metadata) {
    formData.append('metadata', JSON.stringify(metadata));
  }

  const response = await apiClient.post<ApiResponse<Document>>(
    `${API_BASE}/knowledge-bases/${kbId}/documents`,
    formData,
    {
      headers: {
        ...getKnowledgeHeaders(),
        'Content-Type': 'multipart/form-data',
      },
    }
  );
  return response.data.data;
}

export async function fetchDocuments(
  kbId: string,
  params?: { page?: number; limit?: number }
): Promise<{
  items: Document[];
  page: number;
  limit: number;
  total: number;
  totalPages: number;
}> {
  const response = await apiClient.get<ApiResponse<Document[]>>(
    `${API_BASE}/knowledge-bases/${kbId}/documents`,
    params,
    { headers: getKnowledgeHeaders() }
  );
  const { data, meta } = response.data;
  return {
    items: data,
    page: meta?.page || 1,
    limit: meta?.limit || 20,
    total: meta?.total || 0,
    totalPages: meta?.totalPages || 0,
  };
}

export async function fetchDocument(id: string): Promise<Document> {
  const response = await apiClient.get<ApiResponse<Document>>(
    `${API_BASE}/documents/${id}`,
    undefined,
    { headers: getKnowledgeHeaders() }
  );
  return response.data.data;
}

export async function deleteDocument(id: string): Promise<void> {
  await apiClient.delete<ApiResponse<void>>(
    `${API_BASE}/documents/${id}`,
    { headers: getKnowledgeHeaders() }
  );
}

// Search API
export async function searchKnowledgeBase(data: SearchRequest): Promise<SearchResponse> {
  const response = await apiClient.post<ApiResponse<SearchResponse>>(
    `${API_BASE}/search`,
    data,
    { headers: getKnowledgeHeaders() }
  );
  return response.data.data;
}

// Helper functions
export function getDocumentTypeFromMimeType(mimeType: string): Document['type'] {
  if (mimeType.includes('pdf')) return 'pdf';
  if (mimeType.includes('word') || mimeType.includes('document')) return 'word';
  if (mimeType.includes('markdown') || mimeType.includes('md')) return 'markdown';
  if (mimeType.includes('html')) return 'html';
  if (mimeType.includes('text')) return 'text';
  return 'text';
}

export function getDocumentIcon(type: Document['type']): string {
  const icons: Record<Document['type'], string> = {
    pdf: '📄',
    word: '📝',
    markdown: '📑',
    text: '📃',
    html: '🌐',
    code: '💻',
  };
  return icons[type] || '📄';
}

export function formatFileSize(bytes: number): string {
  if (bytes === 0) return '0 B';
  const k = 1024;
  const sizes = ['B', 'KB', 'MB', 'GB'];
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
}
