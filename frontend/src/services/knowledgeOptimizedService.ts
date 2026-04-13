/**
 * 优化的知识库服务
 * 移除 Mock 回退，实现真实的向量化、索引和检索
 */

import { apiClient } from './api-simple';

export interface KnowledgeDocument {
  id: string;
  title: string;
  content: string;
  fileUrl: string;
  fileType: string;
  fileSize: number;
  uploader: {
    id: string;
    name: string;
    avatar?: string;
  };
  tags: string[];
  vectorized: boolean;
  indexed: boolean;
  createdAt: string;
  updatedAt: string;
}

export interface VectorSearchResult {
  id: string;
  title: string;
  content: string;
  similarity: number;
  metadata: Record<string, any>;
}

export interface KnowledgeGraph {
  nodes: Array<{
    id: string;
    label: string;
    type: string;
    metadata: Record<string, any>;
  }>;
  edges: Array<{
    source: string;
    target: string;
    label: string;
    weight: number;
  }>;
}

/**
 * 文档管理 API
 */
export const knowledgeDocumentApi = {
  /**
   * 上传文档
   */
  async upload(file: File, metadata: {
    title: string;
    tags: string[];
    description?: string;
  }) {
    const formData = new FormData();
    formData.append('file', file);
    formData.append('title', metadata.title);
    formData.append('tags', JSON.stringify(metadata.tags));
    if (metadata.description) {
      formData.append('description', metadata.description);
    }

    const response = await apiClient.post('/v2/knowledge/documents/upload', formData, {
      headers: {
        'Content-Type': 'multipart/form-data',
      },
    });
    return response;
  },

  /**
   * 获取文档列表
   */
  async list(params: {
    page?: number;
    limit?: number;
    search?: string;
    tag?: string;
    sort?: 'latest' | 'popular';
  } = {}) {
    const response = await apiClient.get('/v2/knowledge/documents', params);
    return response;
  },

  /**
   * 获取文档详情
   */
  async get(documentId: string) {
    const response = await apiClient.get(`/v2/knowledge/documents/${documentId}`);
    return response;
  },

  /**
   * 删除文档
   */
  async delete(documentId: string) {
    await apiClient.delete(`/v2/knowledge/documents/${documentId}`);
  },

  /**
   * 获取用户上传的文档
   */
  async getUserDocuments(params: {
    page?: number;
    limit?: number;
  } = {}) {
    const response = await apiClient.get('/v2/knowledge/documents/my', params);
    return response;
  },

  /**
   * 更新文档元数据
   */
  async updateMetadata(documentId: string, metadata: {
    title?: string;
    tags?: string[];
    description?: string;
  }) {
    const response = await apiClient.put(`/v2/knowledge/documents/${documentId}`, metadata);
    return response;
  },
};

/**
 * 向量化和索引 API
 */
export const knowledgeVectorizationApi = {
  /**
   * 向量化文档
   */
  async vectorizeDocument(documentId: string) {
    const response = await apiClient.post(`/v2/knowledge/documents/${documentId}/vectorize`, {});
    return response;
  },

  /**
   * 获取向量化状态
   */
  async getVectorizationStatus(documentId: string) {
    const response = await apiClient.get(`/v2/knowledge/documents/${documentId}/vectorization-status`);
    return response;
  },

  /**
   * 批量向量化
   */
  async batchVectorize(documentIds: string[]) {
    const response = await apiClient.post('/v2/knowledge/documents/batch-vectorize', {
      documentIds,
    });
    return response;
  },

  /**
   * 获取向量空间统计
   */
  async getVectorSpaceStats() {
    const response = await apiClient.get('/v2/knowledge/vector-space/stats');
    return response;
  },

  /**
   * 重建索引
   */
  async rebuildIndex() {
    const response = await apiClient.post('/v2/knowledge/index/rebuild', {});
    return response;
  },

  /**
   * 获取索引状态
   */
  async getIndexStatus() {
    const response = await apiClient.get('/v2/knowledge/index/status');
    return response;
  },
};

/**
 * 搜索 API
 */
export const knowledgeSearchApi = {
  /**
   * 向量相似度搜索
   */
  async vectorSearch(query: string, params: {
    limit?: number;
    threshold?: number;
    filters?: Record<string, any>;
  } = {}) {
    const response = await apiClient.post('/v2/knowledge/search/vector', {
      query,
      limit: params.limit || 10,
      threshold: params.threshold || 0.5,
      filters: params.filters,
    });
    return response;
  },

  /**
   * 全文搜索
   */
  async fullTextSearch(query: string, params: {
    page?: number;
    limit?: number;
    filters?: Record<string, any>;
  } = {}) {
    const response = await apiClient.get('/v2/knowledge/search/fulltext', {
        q: query,
        page: params.page || 1,
        limit: params.limit || 10,
        filters: params.filters,
      });
    return response;
  },

  /**
   * 混合搜索（向量 + 全文）
   */
  async hybridSearch(query: string, params: {
    limit?: number;
    vectorWeight?: number;
    textWeight?: number;
    filters?: Record<string, any>;
  } = {}) {
    const response = await apiClient.post('/v2/knowledge/search/hybrid', {
      query,
      limit: params.limit || 10,
      vectorWeight: params.vectorWeight || 0.6,
      textWeight: params.textWeight || 0.4,
      filters: params.filters,
    });
    return response;
  },

  /**
   * 获取搜索建议
   */
  async getSuggestions(query: string, limit: number = 5) {
    const response = await apiClient.get('/v2/knowledge/search/suggestions', { q: query, limit });
    return response;
  },

  /**
   * 获取热门搜索词
   */
  async getTrendingSearches(limit: number = 10) {
    const response = await apiClient.get('/v2/knowledge/search/trending', { limit });
    return response;
  },
};

/**
 * 知识图谱 API
 */
export const knowledgeGraphApi = {
  /**
   * 构建知识图谱
   */
  async buildGraph(params: {
    documentIds?: string[];
    tags?: string[];
    depth?: number;
  } = {}) {
    const response = await apiClient.post('/v2/knowledge/graph/build', params);
    return response;
  },

  /**
   * 获取知识图谱
   */
  async getGraph(params: {
    documentIds?: string[];
    tags?: string[];
    depth?: number;
  } = {}) {
    const response = await apiClient.get('/v2/knowledge/graph', params);
    return response;
  },

  /**
   * 获取节点详情
   */
  async getNodeDetails(nodeId: string) {
    const response = await apiClient.get(`/v2/knowledge/graph/nodes/${nodeId}`);
    return response;
  },

  /**
   * 获取相关节点
   */
  async getRelatedNodes(nodeId: string, params: {
    limit?: number;
    depth?: number;
  } = {}) {
    const response = await apiClient.get(`/v2/knowledge/graph/nodes/${nodeId}/related`, params);
    return response;
  },

  /**
   * 获取图谱统计
   */
  async getGraphStats() {
    const response = await apiClient.get('/v2/knowledge/graph/stats');
    return response;
  },
};

/**
 * 知识库分析 API
 */
export const knowledgeAnalyticsApi = {
  /**
   * 获取文档统计
   */
  async getDocumentStats() {
    const response = await apiClient.get('/v2/knowledge/analytics/documents');
    return response;
  },

  /**
   * 获取搜索统计
   */
  async getSearchStats(params: {
    startDate?: string;
    endDate?: string;
  } = {}) {
    const response = await apiClient.get('/v2/knowledge/analytics/searches', params);
    return response;
  },

  /**
   * 获取热门文档
   */
  async getPopularDocuments(limit: number = 10) {
    const response = await apiClient.get('/v2/knowledge/analytics/popular-documents', { limit });
    return response;
  },

  /**
   * 获取用户行为统计
   */
  async getUserBehaviorStats(params: {
    startDate?: string;
    endDate?: string;
  } = {}) {
    const response = await apiClient.get('/v2/knowledge/analytics/user-behavior', params);
    return response;
  },

  /**
   * 获取知识库健康状态
   */
  async getHealthStatus() {
    const response = await apiClient.get('/v2/knowledge/analytics/health');
    return response;
  },
};

/**
 * 知识库管理 API
 */
export const knowledgeManagementApi = {
  /**
   * 导出知识库
   */
  async exportKnowledgeBase(params: {
    format?: 'json' | 'csv' | 'pdf';
    documentIds?: string[];
    tags?: string[];
  } = {}) {
    const response = await apiClient.post('/v2/knowledge/export', params, {
      responseType: 'blob',
    } as any);
    return response;
  },

  /**
   * 导入知识库
   */
  async importKnowledgeBase(file: File) {
    const formData = new FormData();
    formData.append('file', file);

    const response = await apiClient.post('/v2/knowledge/import', formData, {
      headers: {
        'Content-Type': 'multipart/form-data',
      },
    });
    return response;
  },

  /**
   * 清理重复文档
   */
  async deduplicateDocuments(params: {
    threshold?: number;
  } = {}) {
    const response = await apiClient.post('/v2/knowledge/deduplicate', params);
    return response;
  },

  /**
   * 获取知识库配置
   */
  async getConfiguration() {
    const response = await apiClient.get('/v2/knowledge/configuration');
    return response;
  },

  /**
   * 更新知识库配置
   */
  async updateConfiguration(config: Record<string, any>) {
    const response = await apiClient.put('/v2/knowledge/configuration', config);
    return response;
  },
};

/**
 * 错误处理辅助函数
 */
export const handleKnowledgeError = (error: any) => {
  if (error.response?.status === 503) {
    throw new Error('知识库服务暂时不可用，请稍后重试');
  }
  if (error.response?.status === 404) {
    throw new Error('请求的资源不存在');
  }
  if (error.response?.status === 400) {
    throw new Error(error.response?.data?.message || '请求参数错误');
  }
  throw error;
};
