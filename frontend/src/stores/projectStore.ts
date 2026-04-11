import { create } from 'zustand';

// Minimal project type; extend as needed by console features.
export type Project = {
  id: string;
  name?: string;
  [key: string]: unknown;
};

export type ProjectState = {
  currentProject: Project | null;
  setCurrentProject: (project: Project | null) => void;
};

export const useProjectStore = create<ProjectState>((set) => ({
  currentProject: null,
  setCurrentProject: (project) => set({ currentProject: project }),
}));
