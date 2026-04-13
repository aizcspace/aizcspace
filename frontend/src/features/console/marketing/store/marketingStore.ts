import { create } from 'zustand';
import { devtools, persist } from 'zustand/middleware';

interface MarketingState {
  // UI State only - 服务端数据请使用 TanStack Query (hooks/useMarketing.ts)
  activeTab: 'content' | 'social' | 'ads' | 'analytics' | 'crm';
  isGenerating: boolean;
  generationProgress: number;

  // Actions
  setActiveTab: (tab: MarketingState['activeTab']) => void;
  setIsGenerating: (isGenerating: boolean) => void;
  setGenerationProgress: (progress: number) => void;
}

export const useMarketingStore = create<MarketingState>()(
  devtools(
    persist(
      (set) => ({
        activeTab: 'content',
        isGenerating: false,
        generationProgress: 0,

        setActiveTab: (tab) => set({ activeTab: tab }),
        setIsGenerating: (isGenerating) => set({ isGenerating }),
        setGenerationProgress: (progress) => set({ generationProgress: progress }),
      }),
      {
        name: 'marketing-store',
        partialize: (state) => ({
          activeTab: state.activeTab,
        }),
      }
    ),
    { name: 'MarketingStore' }
  )
);

export default useMarketingStore;
