import { create } from 'zustand';
import { persist } from 'zustand/middleware';

export interface Workflow {
  id: string;
  name: string;
  nameEn?: string;
  description?: string;
  descriptionEn?: string;
  tags?: string[];
  owner: 'system' | 'me' | 'other';
  visibility: 'system' | 'private' | 'public';
  runs?: number;
  successRate?: number;
  updatedAt?: string;
  likes?: number;
  category?: string;
  priceAIZC?: number;
  graph?: { nodes: any[]; edges: any[] };
}

interface WorkflowStore {
  workflows: Workflow[];
  currentWorkflow: Workflow | null;
  favorites: string[];
  setWorkflows: (workflows: Workflow[]) => void;
  setCurrentWorkflow: (workflow: Workflow | null) => void;
  addWorkflow: (workflow: Workflow) => void;
  updateWorkflow: (id: string, updates: Partial<Workflow>) => void;
  deleteWorkflow: (id: string) => void;
  toggleFavorite: (id: string) => void;
}

export type WorkflowState = WorkflowStore;

export const useWorkflowStore = create<WorkflowStore>()(
  persist(
    (set, get) => ({
      workflows: [],
      currentWorkflow: null,
      favorites: [],

      setWorkflows: (workflows) => set({ workflows }),

      setCurrentWorkflow: (workflow) => set({ currentWorkflow: workflow }),

      addWorkflow: (workflow) => set((state) => ({
        workflows: [workflow, ...state.workflows]
      })),

      updateWorkflow: (id, updates) => set((state) => ({
        workflows: state.workflows.map(w =>
          w.id === id ? { ...w, ...updates } : w
        ),
        currentWorkflow: state.currentWorkflow?.id === id
          ? { ...state.currentWorkflow, ...updates }
          : state.currentWorkflow
      })),

      deleteWorkflow: (id) => set((state) => ({
        workflows: state.workflows.filter(w => w.id !== id),
        currentWorkflow: state.currentWorkflow?.id === id ? null : state.currentWorkflow,
        favorites: state.favorites.filter(fid => fid !== id)
      })),

      toggleFavorite: (id) => set((state) => ({
        favorites: state.favorites.includes(id)
          ? state.favorites.filter(fid => fid !== id)
          : [...state.favorites, id]
      })),

      isFavorite: (id) => get().favorites.includes(id),

      clearWorkflows: () => set({ workflows: [], currentWorkflow: null })
    }),
    {
      name: 'workflow-store',
      partialize: (state) => ({ favorites: state.favorites })
    }
  )
);
