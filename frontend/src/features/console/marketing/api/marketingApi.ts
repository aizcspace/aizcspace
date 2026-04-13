import { apiClient } from '@/services/api/client';

// Types
export interface MarketingContent {
  id: string;
  project_id: string;
  type: 'copy' | 'poster' | 'video' | 'email';
  title: string;
  content: string;
  media_url?: string;
  template_id?: string;
  status: 'draft' | 'published' | 'archived';
  metadata: {
    word_count?: number;
    tone?: string;
    target?: string;
    keywords?: string[];
    generated_by?: string;
  };
  created_by: string;
  created_at: string;
  updated_at: string;
}

export interface ContentTemplate {
  id: string;
  name: string;
  type: 'copy' | 'poster' | 'video' | 'email';
  description: string;
  structure: string;
  example: string;
  tags: string[];
  is_public: boolean;
  created_by: string;
  created_at: string;
  updated_at: string;
}

export interface GenerateCopyRequest {
  product_name: string;
  product_type: string;
  target_audience: string;
  goal: string;
  tone?: string;
  max_words?: number;
  keywords?: string[];
  template_id?: string;
}

export interface GeneratePosterRequest {
  product_name: string;
  product_type: string;
  target_audience: string;
  style?: string;
  template_id?: string;
}

export interface EnhanceContentRequest {
  content_id: string;
  enhancement_type: 'more_persuasive' | 'shorter' | 'more_professional' | 'more_casual' | 'add_urgency';
}

export interface ScheduledPost {
  id: string;
  project_id: string;
  content_id?: string;
  content: string;
  platforms: ('twitter' | 'discord' | 'telegram' | 'reddit')[];
  scheduled_at: string;
  published_at?: string;
  status: 'pending' | 'published' | 'failed' | 'cancelled';
  job_id?: string;
  error_message?: string;
  platform_ids?: Record<string, string>;
  created_at: string;
  updated_at: string;
}

export interface SocialAccount {
  id: string;
  project_id: string;
  platform: 'twitter' | 'discord' | 'telegram' | 'reddit';
  account_name: string;
  account_id: string;
  token_expiry: string;
  status: 'active' | 'inactive' | 'expired';
  followers: number;
  created_at: string;
  updated_at: string;
}

export interface AdCampaign {
  id: string;
  project_id: string;
  name: string;
  description: string;
  platform: 'google' | 'facebook' | 'twitter' | 'linkedin';
  budget: number;
  daily_budget: number;
  spent: number;
  start_date: string;
  end_date?: string;
  targeting: {
    age_min?: number;
    age_max?: number;
    gender?: string;
    locations?: string[];
    interests?: string[];
    languages?: string[];
    custom_audience?: string;
  };
  creatives: {
    id: string;
    type: string;
    headline: string;
    description: string;
    image_url?: string;
    video_url?: string;
    cta_text: string;
    landing_url: string;
  }[];
  status: 'draft' | 'active' | 'paused' | 'completed';
  external_id?: string;
  metrics: {
    impressions: number;
    clicks: number;
    ctr: number;
    conversions: number;
    cvr: number;
    cost_per_click: number;
    cost_per_conversion: number;
    roas: number;
  };
  created_at: string;
  updated_at: string;
}

export interface AudienceSegment {
  id: string;
  project_id: string;
  name: string;
  description: string;
  size: number;
  match_rate: number;
  demographics: {
    age_range?: string;
    gender?: string;
    location?: string;
    interests?: string[];
    income?: string;
    education?: string;
  };
  source: string;
  tags: string[];
  created_at: string;
  updated_at: string;
}

export interface CRMContact {
  id: string;
  project_id: string;
  email: string;
  phone?: string;
  first_name: string;
  last_name: string;
  company?: string;
  title?: string;
  source: string;
  status: 'lead' | 'qualified' | 'customer' | 'churned';
  score: number;
  tags: string[];
  custom_fields: Record<string, unknown>;
  last_contact_at?: string;
  created_at: string;
  updated_at: string;
}

export interface DashboardStats {
  total_campaigns: number;
  active_campaigns: number;
  total_budget: number;
  total_spent: number;
  total_impressions: number;
  total_clicks: number;
  avg_ctr: number;
  total_conversions: number;
  avg_cvr: number;
  total_revenue: number;
  roas: number;
}

export interface FunnelStep {
  step: string;
  users: number;
  conversion_rate: number;
  drop_off_rate: number;
}

export interface AttributionResult {
  channel: string;
  conversions: number;
  revenue: number;
  percentage: number;
}

// Content API
export const contentApi = {
  generateCopy: (data: GenerateCopyRequest) =>
    apiClient.post<MarketingContent>('/marketing/content/generate-copy', data),

  generatePoster: (data: GeneratePosterRequest) =>
    apiClient.post<MarketingContent>('/marketing/content/generate-poster', data),

  enhanceContent: (data: EnhanceContentRequest) =>
    apiClient.post<MarketingContent>('/marketing/content/enhance', data),

  listContents: (params?: { type?: string; limit?: number; offset?: number }) =>
    apiClient.get<{ data: MarketingContent[]; total: number }>('/marketing/content', { params }),

  createContent: (data: Partial<MarketingContent>) =>
    apiClient.post<MarketingContent>('/marketing/content', data),

  getContent: (id: string) =>
    apiClient.get<MarketingContent>(`/marketing/content/${id}`),

  updateContent: (id: string, data: Partial<MarketingContent>) =>
    apiClient.put<MarketingContent>(`/marketing/content/${id}`, data),

  deleteContent: (id: string) =>
    apiClient.delete(`/marketing/content/${id}`),

  publishContent: (id: string) =>
    apiClient.post(`/marketing/content/${id}/publish`, {}),

  listTemplates: (params?: { type?: string; is_public?: boolean }) =>
    apiClient.get<{ data: ContentTemplate[]; total: number }>('/marketing/content/templates', { params }),

  createTemplate: (data: Partial<ContentTemplate>) =>
    apiClient.post<ContentTemplate>('/marketing/content/templates', data),
};

// Social API
export const socialApi = {
  listAccounts: (params?: { platform?: string }) =>
    apiClient.get<SocialAccount[]>('/marketing/social/accounts', { params }),

  createAccount: (data: Partial<SocialAccount>) =>
    apiClient.post<SocialAccount>('/marketing/social/accounts', data),

  deleteAccount: (id: string) =>
    apiClient.delete(`/marketing/social/accounts/${id}`),

  schedulePost: (data: { content: string; platforms: string[]; scheduled_at: string }) =>
    apiClient.post<ScheduledPost>('/marketing/social/schedule', data),

  listScheduledPosts: (params?: { status?: string; limit?: number; offset?: number }) =>
    apiClient.get<{ data: ScheduledPost[]; total: number }>('/marketing/social/schedule', { params }),

  cancelScheduledPost: (id: string) =>
    apiClient.delete(`/marketing/social/schedule/${id}`),

  getUnifiedInbox: (params?: { limit?: number }) =>
    apiClient.get('/marketing/social/inbox', { params }),

  replyToMessage: (data: { platform: string; message_id: string; reply: string }) =>
    apiClient.post('/marketing/social/reply', data),
};

// Ads API
export const adsApi = {
  listCampaigns: (params?: { status?: string; limit?: number; offset?: number }) =>
    apiClient.get<{ data: AdCampaign[]; total: number }>('/marketing/ads/campaigns', { params }),

  createCampaign: (data: Partial<AdCampaign>) =>
    apiClient.post<AdCampaign>('/marketing/ads/campaigns', data),

  getCampaign: (id: string) =>
    apiClient.get<AdCampaign>(`/marketing/ads/campaigns/${id}`),

  updateCampaign: (id: string, data: Partial<AdCampaign>) =>
    apiClient.put<AdCampaign>(`/marketing/ads/campaigns/${id}`, data),

  deleteCampaign: (id: string) =>
    apiClient.delete(`/marketing/ads/campaigns/${id}`),

  launchCampaign: (id: string) =>
    apiClient.post(`/marketing/ads/campaigns/${id}/launch`, {}),

  pauseCampaign: (id: string) =>
    apiClient.post(`/marketing/ads/campaigns/${id}/pause`, {}),

  resumeCampaign: (id: string) =>
    apiClient.post(`/marketing/ads/campaigns/${id}/resume`, {}),

  getCampaignMetrics: (id: string) =>
    apiClient.get<AdCampaign['metrics']>(`/marketing/ads/campaigns/${id}/metrics`),

  calculateROI: (id: string) =>
    apiClient.get<{ roi: number }>(`/marketing/ads/campaigns/${id}/roi`),

  getBudgetRecommendation: () =>
    apiClient.get('/marketing/ads/budget-recommendation'),
};

// Analytics API
export const analyticsApi = {
  getDashboardStats: () =>
    apiClient.get<DashboardStats>('/marketing/analytics/dashboard'),

  analyzeFunnel: (params?: { steps?: string[]; start_time?: string; end_time?: string }) =>
    apiClient.get<FunnelStep[]>('/marketing/analytics/funnel', { params }),

  analyzeCohort: (params?: { start_date?: string; end_date?: string; cohort_size?: number }) =>
    apiClient.get('/marketing/analytics/cohort', { params }),

  analyzeAttribution: (params?: { model?: string; start_time?: string; end_time?: string }) =>
    apiClient.get<AttributionResult[]>('/marketing/analytics/attribution', { params }),

  getUserProfile: (userId: string) =>
    apiClient.get(`/marketing/analytics/user-profile/${userId}`),

  getAudienceInsights: () =>
    apiClient.get('/marketing/analytics/audience-insights'),

  generateReport: (params: { type: string; start_time?: string; end_time?: string }) =>
    apiClient.get('/marketing/analytics/reports', { params }),
};

// CRM API
export const crmApi = {
  listContacts: (params?: { status?: string; limit?: number; offset?: number }) =>
    apiClient.get<{ data: CRMContact[]; total: number }>('/marketing/crm/contacts', { params }),

  createContact: (data: Partial<CRMContact>) =>
    apiClient.post<CRMContact>('/marketing/crm/contacts', data),

  getContact: (id: string) =>
    apiClient.get<CRMContact>(`/marketing/crm/contacts/${id}`),

  updateContact: (id: string, data: Partial<CRMContact>) =>
    apiClient.put<CRMContact>(`/marketing/crm/contacts/${id}`, data),

  deleteContact: (id: string) =>
    apiClient.delete(`/marketing/crm/contacts/${id}`),

  addContactTag: (id: string, tag: string) =>
    apiClient.post(`/marketing/crm/contacts/${id}/tags`, { tag }),

  removeContactTag: (id: string, tag: string) =>
    apiClient.delete(`/marketing/crm/contacts/${id}/tags/${tag}`),

  updateContactStatus: (id: string, status: CRMContact['status']) =>
    apiClient.post(`/marketing/crm/contacts/${id}/status`, { status }),

  searchContacts: (params: { q: string; limit?: number }) =>
    apiClient.get<CRMContact[]>('/marketing/crm/contacts/search', { params }),
};

export default {
  content: contentApi,
  social: socialApi,
  ads: adsApi,
  analytics: analyticsApi,
  crm: crmApi,
};
