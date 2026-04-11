/**
 * Agent 进化监控面板 — Zustand Store
 * 管理 UI 状态（选中 tab、当前筛选、进化触发状态等）
 */

import { create } from 'zustand';
import { devtools } from 'zustand/middleware';
import type { EvolveStrategy, MutationCategory } from './types';

type DashboardTab = 'timeline' | 'genes' | 'memory' | 'capsules' | 'reflections';

interface EvolutionUIState {
  // ── 当前 Agent ──────────────────────────────────────
  agentId: string;
  setAgentId: (id: string) => void;

  // ── 面板 Tab ────────────────────────────────────────
  activeTab: DashboardTab;
  setActiveTab: (tab: DashboardTab) => void;

  // ── 进化策略（本地选择，提交后同步后端）──────────────
  pendingStrategy: EvolveStrategy;
  setPendingStrategy: (s: EvolveStrategy) => void;

  // ── 事件时间线筛选 ───────────────────────────────────
  timelineFilter: MutationCategory | 'all';
  setTimelineFilter: (f: MutationCategory | 'all') => void;

  timelinePage: number;
  setTimelinePage: (p: number) => void;

  // ── 基因库 ──────────────────────────────────────────
  geneSearchQuery: string;
  setGeneSearchQuery: (q: string) => void;

  // ── 进化触发弹窗 ─────────────────────────────────────
  triggerDialogOpen: boolean;
  openTriggerDialog: () => void;
  closeTriggerDialog: () => void;

  // ── 固化弹窗 ─────────────────────────────────────────
  solidifyDialogOpen: boolean;
  solidifyEventId: string | null;
  openSolidifyDialog: (eventId: string) => void;
  closeSolidifyDialog: () => void;

  // ── GEP Prompt 详情弹窗 ──────────────────────────────
  promptDialogOpen: boolean;
  promptContent: string;
  openPromptDialog: (prompt: string) => void;
  closePromptDialog: () => void;

  // ── 记忆图选中节点 ───────────────────────────────────
  selectedMemoryNodeId: string | null;
  selectMemoryNode: (id: string | null) => void;
}

export const useEvolutionStore = create<EvolutionUIState>()(
  devtools(
    (set) => ({
      // 初始 agent（实际使用时由父组件注入）
      agentId: '',
      setAgentId: (id) => set({ agentId: id }),

      activeTab: 'timeline',
      setActiveTab: (tab) => set({ activeTab: tab }),

      pendingStrategy: 'balanced',
      setPendingStrategy: (s) => set({ pendingStrategy: s }),

      timelineFilter: 'all',
      setTimelineFilter: (f) => set({ timelineFilter: f, timelinePage: 1 }),

      timelinePage: 1,
      setTimelinePage: (p) => set({ timelinePage: p }),

      geneSearchQuery: '',
      setGeneSearchQuery: (q) => set({ geneSearchQuery: q }),

      triggerDialogOpen: false,
      openTriggerDialog: () => set({ triggerDialogOpen: true }),
      closeTriggerDialog: () => set({ triggerDialogOpen: false }),

      solidifyDialogOpen: false,
      solidifyEventId: null,
      openSolidifyDialog: (eventId) =>
        set({ solidifyDialogOpen: true, solidifyEventId: eventId }),
      closeSolidifyDialog: () =>
        set({ solidifyDialogOpen: false, solidifyEventId: null }),

      promptDialogOpen: false,
      promptContent: '',
      openPromptDialog: (prompt) =>
        set({ promptDialogOpen: true, promptContent: prompt }),
      closePromptDialog: () =>
        set({ promptDialogOpen: false, promptContent: '' }),

      selectedMemoryNodeId: null,
      selectMemoryNode: (id) => set({ selectedMemoryNodeId: id }),
    }),
    { name: 'EvolutionStore' },
  ),
);
