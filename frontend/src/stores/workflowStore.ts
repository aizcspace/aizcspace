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
  favorites: string[];
  toggleFavorite: (id: string) => void;
  isFavorite: (id: string) => boolean;
  clearFavorites: () => void;
}

export type WorkflowState = WorkflowStore;

export const useWorkflowStore = create<WorkflowStore>()(
  persist(
    (set, get) => ({
      favorites: [],

      toggleFavorite: (id) => set((state) => ({
        favorites: state.favorites.includes(id)
          ? state.favorites.filter(fid => fid !== id)
          : [...state.favorites, id]
      })),

      isFavorite: (id) => get().favorites.includes(id),

      clearFavorites: () => set({ favorites: [] })
    }),
    {
      name: 'workflow-store',
      partialize: (state) => ({ favorites: state.favorites })
    }
  )
);
