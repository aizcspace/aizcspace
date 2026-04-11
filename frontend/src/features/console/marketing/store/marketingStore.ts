import { create } from 'zustand';
import { devtools } from 'zustand/middleware';
import type {
  MarketingContent,
  ScheduledPost,
  AdCampaign,
  AudienceSegment,
  CRMContact,
  DashboardStats,
} from '../api/marketingApi';

interface MarketingState {
  // Content
  contents: MarketingContent[];
  selectedContent: MarketingContent | null;
  contentLoading: boolean;
  contentTotal: number;

  // Scheduled Posts
  scheduledPosts: ScheduledPost[];
  postsLoading: boolean;
  postsTotal: number;

  // Campaigns
  campaigns: AdCampaign[];
  selectedCampaign: AdCampaign | null;
  campaignsLoading: boolean;
  campaignsTotal: number;

  // Audience
  audienceSegments: AudienceSegment[];
  audienceLoading: boolean;
  audienceTotal: number;

  // CRM
  contacts: CRMContact[];
  selectedContact: CRMContact | null;
  contactsLoading: boolean;
  contactsTotal: number;

  // Analytics
  dashboardStats: DashboardStats | null;
  statsLoading: boolean;

  // UI State
  activeTab: 'content' | 'social' | 'ads' | 'analytics' | 'crm';
  isGenerating: boolean;
  generationProgress: number;

  // Actions
  setActiveTab: (tab: MarketingState['activeTab']) => void;
  setContents: (contents: MarketingContent[], total: number) => void;
  setSelectedContent: (content: MarketingContent | null) => void;
  setContentLoading: (loading: boolean) => void;
  addContent: (content: MarketingContent) => void;
  updateContent: (content: MarketingContent) => void;
  removeContent: (id: string) => void;

  setScheduledPosts: (posts: ScheduledPost[], total: number) => void;
  setPostsLoading: (loading: boolean) => void;
  addScheduledPost: (post: ScheduledPost) => void;
  updateScheduledPost: (post: ScheduledPost) => void;

  setCampaigns: (campaigns: AdCampaign[], total: number) => void;
  setSelectedCampaign: (campaign: AdCampaign | null) => void;
  setCampaignsLoading: (loading: boolean) => void;
  addCampaign: (campaign: AdCampaign) => void;
  updateCampaign: (campaign: AdCampaign) => void;
  removeCampaign: (id: string) => void;

  setAudienceSegments: (segments: AudienceSegment[], total: number) => void;
  setAudienceLoading: (loading: boolean) => void;
  addAudienceSegment: (segment: AudienceSegment) => void;
  updateAudienceSegment: (segment: AudienceSegment) => void;
  removeAudienceSegment: (id: string) => void;

  setContacts: (contacts: CRMContact[], total: number) => void;
  setSelectedContact: (contact: CRMContact | null) => void;
  setContactsLoading: (loading: boolean) => void;
  addContact: (contact: CRMContact) => void;
  updateContact: (contact: CRMContact) => void;
  removeContact: (id: string) => void;

  setDashboardStats: (stats: DashboardStats) => void;
  setStatsLoading: (loading: boolean) => void;

  setIsGenerating: (isGenerating: boolean) => void;
  setGenerationProgress: (progress: number) => void;
}

export const useMarketingStore = create<MarketingState>()(
  devtools(
    (set) => ({
      // Initial state
      contents: [],
      selectedContent: null,
      contentLoading: false,
      contentTotal: 0,

      scheduledPosts: [],
      postsLoading: false,
      postsTotal: 0,

      campaigns: [],
      selectedCampaign: null,
      campaignsLoading: false,
      campaignsTotal: 0,

      audienceSegments: [],
      audienceLoading: false,
      audienceTotal: 0,

      contacts: [],
      selectedContact: null,
      contactsLoading: false,
      contactsTotal: 0,

      dashboardStats: null,
      statsLoading: false,

      activeTab: 'content',
      isGenerating: false,
      generationProgress: 0,

      // Actions
      setActiveTab: (tab) => set({ activeTab: tab }),

      setContents: (contents, total) => set({ contents, contentTotal: total }),
      setSelectedContent: (content) => set({ selectedContent: content }),
      setContentLoading: (loading) => set({ contentLoading: loading }),
      addContent: (content) =>
        set((state) => ({
          contents: [content, ...state.contents],
          contentTotal: state.contentTotal + 1,
        })),
      updateContent: (content) =>
        set((state) => ({
          contents: state.contents.map((c) =>
            c.id === content.id ? content : c
          ),
        })),
      removeContent: (id) =>
        set((state) => ({
          contents: state.contents.filter((c) => c.id !== id),
          contentTotal: state.contentTotal - 1,
        })),

      setScheduledPosts: (posts, total) =>
        set({ scheduledPosts: posts, postsTotal: total }),
      setPostsLoading: (loading) => set({ postsLoading: loading }),
      addScheduledPost: (post) =>
        set((state) => ({
          scheduledPosts: [post, ...state.scheduledPosts],
          postsTotal: state.postsTotal + 1,
        })),
      updateScheduledPost: (post) =>
        set((state) => ({
          scheduledPosts: state.scheduledPosts.map((p) =>
            p.id === post.id ? post : p
          ),
        })),

      setCampaigns: (campaigns, total) =>
        set({ campaigns, campaignsTotal: total }),
      setSelectedCampaign: (campaign) => set({ selectedCampaign: campaign }),
      setCampaignsLoading: (loading) => set({ campaignsLoading: loading }),
      addCampaign: (campaign) =>
        set((state) => ({
          campaigns: [campaign, ...state.campaigns],
          campaignsTotal: state.campaignsTotal + 1,
        })),
      updateCampaign: (campaign) =>
        set((state) => ({
          campaigns: state.campaigns.map((c) =>
            c.id === campaign.id ? campaign : c
          ),
        })),
      removeCampaign: (id) =>
        set((state) => ({
          campaigns: state.campaigns.filter((c) => c.id !== id),
          campaignsTotal: state.campaignsTotal - 1,
        })),

      setAudienceSegments: (segments, total) =>
        set({ audienceSegments: segments, audienceTotal: total }),
      setAudienceLoading: (loading) => set({ audienceLoading: loading }),
      addAudienceSegment: (segment) =>
        set((state) => ({
          audienceSegments: [segment, ...state.audienceSegments],
          audienceTotal: state.audienceTotal + 1,
        })),
      updateAudienceSegment: (segment) =>
        set((state) => ({
          audienceSegments: state.audienceSegments.map((s) =>
            s.id === segment.id ? segment : s
          ),
        })),
      removeAudienceSegment: (id) =>
        set((state) => ({
          audienceSegments: state.audienceSegments.filter((s) => s.id !== id),
          audienceTotal: state.audienceTotal - 1,
        })),

      setContacts: (contacts, total) => set({ contacts, contactsTotal: total }),
      setSelectedContact: (contact) => set({ selectedContact: contact }),
      setContactsLoading: (loading) => set({ contactsLoading: loading }),
      addContact: (contact) =>
        set((state) => ({
          contacts: [contact, ...state.contacts],
          contactsTotal: state.contactsTotal + 1,
        })),
      updateContact: (contact) =>
        set((state) => ({
          contacts: state.contacts.map((c) =>
            c.id === contact.id ? contact : c
          ),
        })),
      removeContact: (id) =>
        set((state) => ({
          contacts: state.contacts.filter((c) => c.id !== id),
          contactsTotal: state.contactsTotal - 1,
        })),

      setDashboardStats: (stats) => set({ dashboardStats: stats }),
      setStatsLoading: (loading) => set({ statsLoading: loading }),

      setIsGenerating: (isGenerating) => set({ isGenerating }),
      setGenerationProgress: (progress) => set({ generationProgress: progress }),
    }),
    { name: 'MarketingStore' }
  )
);

export default useMarketingStore;
