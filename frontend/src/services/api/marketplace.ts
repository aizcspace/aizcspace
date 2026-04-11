// Marketplace API Client for GAAS Platform
// Unified marketplace for AI Models, APIs, MCPs, Skills, CLI tools, and Talent

import { apiClient } from './client';

// Resource Types
export type ResourceType = 'ai-model' | 'api' | 'mcp' | 'skill' | 'cli' | 'talent' | 'recipe';

export type ResourceStatus = 'draft' | 'pending' | 'approved' | 'rejected';

export type PriceModel = 'free' | 'one_time' | 'monthly' | 'yearly';

export type PaymentType = 'one_time' | 'monthly' | 'yearly';

// Resource Interfaces
export interface Resource {
  id: string;
  type: ResourceType;
  name: string;
  slug: string;
  description: string;
  short_desc: string;
  owner_id: string;
  owner_name?: string;
  owner_avatar?: string;

  // Pricing
  price_model: PriceModel;
  price: number;
  monthly_price: number;
  yearly_price: number;

  // Statistics
  downloads: number;
  views: number;
  rating: number;
  review_count: number;

  // Categorization
  tags: string[];
  categories: string[];

  // Content
  content: Record<string, unknown>;
  metadata: Record<string, unknown>;

  // Version
  latest_version: string;

  // Status
  status: ResourceStatus;
  is_public: boolean;
  is_featured: boolean;
  featured_at?: string;

  // Timestamps
  created_at: string;
  updated_at: string;
}

export interface Review {
  id: string;
  user_id: string;
  user_name?: string;
  user_avatar?: string;
  resource_id: string;
  transaction_id?: string;
  rating: number;
  title: string;
  comment: string;
  pros: string[];
  cons: string[];
  helpful: number;
  not_helpful: number;
  created_at: string;
  updated_at: string;
}

export interface ResourceVersion {
  id: string;
  resource_id: string;
  version: string;
  changelog: string;
  download_url?: string;
  content?: Record<string, unknown>;
  metadata?: Record<string, unknown>;
  is_published: boolean;
  is_deprecated: boolean;
  deprecated_reason?: string;
  created_at: string;
  published_at?: string;
}

export interface SearchFilters {
  type?: ResourceType;
  status?: ResourceStatus;
  category?: string;
  owner_id?: string;
  price_min?: number;
  price_max?: number;
  rating_min?: number;
  price_model?: PriceModel;
  tags?: string[];
  sort_by?: string;
  sort_order?: 'asc' | 'desc';
  exclude_owned?: boolean;
  user_id?: string;
}

export interface SearchResult {
  resources: Resource[];
  total: number;
  page: number;
  page_size: number;
}

export interface ReviewSummary {
  resource_id: string;
  average_rating: number;
  total_reviews: number;
  rating_distribution: Record<number, number>;
}

export interface PurchaseResult {
  transaction_id: string;
  status: string;
  amount: number;
  resource_id: string;
}

// Request Types
export interface CreateResourceRequest {
  type: ResourceType;
  name: string;
  description: string;
  short_desc?: string;
  price_model: PriceModel;
  price?: number;
  monthly_price?: number;
  yearly_price?: number;
  tags?: string[];
  categories?: string[];
  content?: Record<string, unknown>;
  metadata?: Record<string, unknown>;
}

export interface UpdateResourceRequest {
  name?: string;
  description?: string;
  short_desc?: string;
  price_model?: PriceModel;
  price?: number;
  monthly_price?: number;
  yearly_price?: number;
  tags?: string[];
  categories?: string[];
  content?: Record<string, unknown>;
  metadata?: Record<string, unknown>;
  is_public?: boolean;
}

export interface SubmitReviewRequest {
  rating: number;
  title?: string;
  comment: string;
  pros?: string[];
  cons?: string[];
}

export interface CreateVersionRequest {
  version: string;
  changelog: string;
  content?: Record<string, unknown>;
  metadata?: Record<string, unknown>;
}

// Security Types
export interface SecurityReport {
  id: string;
  resource_id: string;
  resource_type: string;
  status: 'pending' | 'scanning' | 'completed' | 'failed';
  risk_level: 'low' | 'medium' | 'high' | 'critical';
  score: number;
  code_scan_result?: CodeScanResult;
  dependency_scan_result?: DependencyScanResult;
  secret_scan_result?: SecretScanResult;
  issues_found: number;
  critical_issues: number;
  high_issues: number;
  medium_issues: number;
  low_issues: number;
  created_at: string;
  updated_at: string;
  completed_at?: string;
  scanner_version: string;
  scan_duration: number;
  approved?: boolean;
  approved_by?: string;
  approved_at?: string;
  approval_notes?: string;
}

export interface CodeScanResult {
  files_scanned: number;
  lines_scanned: number;
  issues_found: number;
  issues_by_severity: Record<string, number>;
  findings: CodeFinding[];
}

export interface CodeFinding {
  rule_id: string;
  title: string;
  description: string;
  severity: string;
  file: string;
  line: number;
  column: number;
  snippet: string;
}

export interface DependencyScanResult {
  dependencies_scanned: number;
  vulnerabilities_found: number;
  vulnerabilities: VulnerabilityFinding[];
}

export interface VulnerabilityFinding {
  package_name: string;
  package_version: string;
  vulnerability_id: string;
  title: string;
  description: string;
  severity: string;
  fixed_version: string;
  references: string[];
}

export interface SecretScanResult {
  files_scanned: number;
  secrets_found: number;
  secrets: SecretFinding[];
}

export interface SecretFinding {
  secret_type: string;
  description: string;
  file: string;
  line: number;
  column: number;
  entropy: number;
}

export interface ScanResourceRequest {
  content: string;
}

// Marketplace API
export const marketplaceApi = {
  // Resource Management
  createResource: (data: CreateResourceRequest) =>
    apiClient.post<Resource>('/marketplace/resources', data),

  getResource: (id: string) =>
    apiClient.get<Resource>(`/marketplace/resources/${id}`),

  getResourceBySlug: (slug: string) =>
    apiClient.get<Resource>(`/marketplace/resources/slug/${slug}`),

  updateResource: (id: string, data: UpdateResourceRequest) =>
    apiClient.put<Resource>(`/marketplace/resources/${id}`, data),

  deleteResource: (id: string) =>
    apiClient.delete<void>(`/marketplace/resources/${id}`),

  // List and Search
  listResources: (filters?: SearchFilters, page = 1, pageSize = 20) =>
    apiClient.get<SearchResult>('/marketplace/resources', {
      ...filters,
      page,
      page_size: pageSize,
    }),

  searchResources: (query: string, filters?: SearchFilters, page = 1, pageSize = 20) =>
    apiClient.get<SearchResult>('/marketplace/search', {
      q: query,
      ...filters,
      page,
      page_size: pageSize,
    }),

  // Recommendations
  getRecommendations: (limit = 10) =>
    apiClient.get<Resource[]>('/marketplace/recommendations', { limit }),

  getTrending: (type?: ResourceType, limit = 10) =>
    apiClient.get<Resource[]>('/marketplace/trending', { type, limit }),

  getNewArrivals: (type?: ResourceType, limit = 10) =>
    apiClient.get<Resource[]>('/marketplace/new-arrivals', { type, limit }),

  getFeatured: (type?: ResourceType, limit = 10) =>
    apiClient.get<Resource[]>('/marketplace/featured', { type, limit }),

  // Categories and Tags
  getCategories: () =>
    apiClient.get<string[]>('/marketplace/categories'),

  getTags: (limit = 50) =>
    apiClient.get<string[]>('/marketplace/tags', { limit }),

  // Purchases
  purchaseResource: (id: string, paymentType: PaymentType) =>
    apiClient.post<PurchaseResult>(`/marketplace/resources/${id}/purchase`, { payment_type: paymentType }),

  checkAccess: (id: string) =>
    apiClient.get<{ has_access: boolean }>(`/marketplace/resources/${id}/access`),

  // Reviews
  getReviews: (resourceId: string, page = 1, pageSize = 20) =>
    apiClient.get<{ reviews: Review[]; total: number }>(`/marketplace/resources/${resourceId}/reviews`, {
      page,
      page_size: pageSize,
    }),

  submitReview: (resourceId: string, data: SubmitReviewRequest) =>
    apiClient.post<Review>(`/marketplace/resources/${resourceId}/reviews`, data),

  voteReview: (reviewId: string, isHelpful: boolean) =>
    apiClient.post<void>(`/marketplace/reviews/${reviewId}/vote`, { is_helpful: isHelpful }),

  getReviewSummary: (resourceId: string) =>
    apiClient.get<ReviewSummary>(`/marketplace/resources/${resourceId}/reviews/summary`),

  // Versions
  getVersions: (resourceId: string, page = 1, pageSize = 20) =>
    apiClient.get<{ versions: ResourceVersion[]; total: number }>(`/marketplace/resources/${resourceId}/versions`, {
      page,
      page_size: pageSize,
    }),

  createVersion: (resourceId: string, data: CreateVersionRequest) =>
    apiClient.post<ResourceVersion>(`/marketplace/resources/${resourceId}/versions`, data),

  getVersion: (versionId: string) =>
    apiClient.get<ResourceVersion>(`/marketplace/versions/${versionId}`),

  publishVersion: (versionId: string) =>
    apiClient.post<void>(`/marketplace/versions/${versionId}/publish`),

  deprecateVersion: (versionId: string, reason?: string) =>
    apiClient.post<void>(`/marketplace/versions/${versionId}/deprecate`, { reason }),

  // Statistics
  incrementViews: (id: string) =>
    apiClient.post<void>(`/marketplace/resources/${id}/views`),

  incrementDownloads: (id: string) =>
    apiClient.post<void>(`/marketplace/resources/${id}/downloads`),

  // Security
  scanResource: (id: string, content: string) =>
    apiClient.post<SecurityReport>(`/marketplace/resources/${id}/scan`, { content }),

  getResourceSecurityReport: (id: string) =>
    apiClient.get<SecurityReport>(`/marketplace/resources/${id}/security-report`),

  getSecurityReport: (reportId: string) =>
    apiClient.get<SecurityReport>(`/marketplace/security-reports/${reportId}`),

  approveSecurityReport: (reportId: string, notes?: string) =>
    apiClient.post<void>(`/marketplace/security-reports/${reportId}/approve`, { notes }),

  rejectSecurityReport: (reportId: string, reason?: string) =>
    apiClient.post<void>(`/marketplace/security-reports/${reportId}/reject`, { reason }),

  listPendingSecurityReports: (page = 1, pageSize = 20) =>
    apiClient.get<{ data: SecurityReport[]; total: number; page: number; size: number }>(
      '/marketplace/admin/security-reports',
      { page, page_size: pageSize }
    ),
};

// Type exports
export type {
  Resource,
  Review,
  ResourceVersion,
  SearchFilters,
  SearchResult,
  ReviewSummary,
  PurchaseResult,
  CreateResourceRequest,
  UpdateResourceRequest,
  SubmitReviewRequest,
  CreateVersionRequest,
  SecurityReport,
  CodeScanResult,
  CodeFinding,
  DependencyScanResult,
  VulnerabilityFinding,
  SecretScanResult,
  SecretFinding,
  ScanResourceRequest,
};

export default marketplaceApi;
