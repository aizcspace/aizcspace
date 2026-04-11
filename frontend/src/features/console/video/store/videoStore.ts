/**
 * 视频工作台 - Zustand Store
 */

import { create } from 'zustand';
import { devtools, persist } from 'zustand/middleware';
import type {
  VideoProject,
  VideoFile,
  VideoEditProject,
  VideoMessage,
  VideoAIAgent,
  VideoWorkflow,
  VideoKnowledgeFile,
} from '../types';

interface VideoState {
  // 当前项目
  currentProject: VideoProject | null;
  setCurrentProject: (project: VideoProject | null) => void;

  // 当前视频
  currentVideo: VideoFile | null;
  setCurrentVideo: (video: VideoFile | null) => void;

  // 编辑项目
  editProject: VideoEditProject | null;
  setEditProject: (project: VideoEditProject | null) => void;

  // 消息列表
  messages: VideoMessage[];
  addMessage: (message: VideoMessage) => void;
  clearMessages: () => void;

  // AI Agents
  agents: VideoAIAgent[];
  setAgents: (agents: VideoAIAgent[]) => void;
  updateAgentStatus: (agentId: string, status: VideoAIAgent['status']) => void;

  // 工作流
  workflows: VideoWorkflow[];
  setWorkflows: (workflows: VideoWorkflow[]) => void;
  addWorkflow: (workflow: VideoWorkflow) => void;
  updateWorkflow: (id: string, updates: Partial<VideoWorkflow>) => void;
  deleteWorkflow: (id: string) => void;

  // 知识库文件
  knowledgeFiles: VideoKnowledgeFile[];
  setKnowledgeFiles: (files: VideoKnowledgeFile[]) => void;
  addKnowledgeFile: (file: VideoKnowledgeFile) => void;
  deleteKnowledgeFile: (id: string) => void;

  // UI状态
  sidebarMode: 'agents' | 'workflows' | 'knowledge';
  setSidebarMode: (mode: 'agents' | 'workflows' | 'knowledge') => void;

  rightSidebarMode: 'team' | 'resources' | 'data';
  setRightSidebarMode: (mode: 'team' | 'resources' | 'data') => void;

  workspaceMode: 'chat' | 'editor' | 'browser' | 'settings';
  setWorkspaceMode: (mode: 'chat' | 'editor' | 'browser' | 'settings') => void;

  // 播放器状态
  isPlaying: boolean;
  setIsPlaying: (playing: boolean) => void;
  currentTime: number;
  setCurrentTime: (time: number) => void;
  duration: number;
  setDuration: (duration: number) => void;
  volume: number;
  setVolume: (volume: number) => void;
  isMuted: boolean;
  setIsMuted: (muted: boolean) => void;

  // 选中状态
  selectedClipId: string | null;
  setSelectedClipId: (id: string | null) => void;

  selectedTrackId: string | null;
  setSelectedTrackId: (id: string | null) => void;

  // 缩放级别
  timelineZoom: number;
  setTimelineZoom: (zoom: number) => void;

  // 历史记录
  history: VideoEditProject[];
  historyIndex: number;
  addToHistory: (project: VideoEditProject) => void;
  undo: () => void;
  redo: () => void;
  canUndo: () => boolean;
  canRedo: () => boolean;
}

export const useVideoStore = create<VideoState>()(
  devtools(
    persist(
      (set, get) => ({
        // 当前项目
        currentProject: null,
        setCurrentProject: (project) => set({ currentProject: project }),

        // 当前视频
        currentVideo: null,
        setCurrentVideo: (video) => set({ currentVideo: video }),

        // 编辑项目
        editProject: null,
        setEditProject: (project) => set({ editProject: project }),

        // 消息列表
        messages: [],
        addMessage: (message) =>
          set((state) => ({ messages: [...state.messages, message] })),
        clearMessages: () => set({ messages: [] }),

        // AI Agents
        agents: [],
        setAgents: (agents) => set({ agents }),
        updateAgentStatus: (agentId, status) =>
          set((state) => ({
            agents: state.agents.map((agent) =>
              agent.id === agentId ? { ...agent, status } : agent
            ),
          })),

        // 工作流
        workflows: [],
        setWorkflows: (workflows) => set({ workflows }),
        addWorkflow: (workflow) =>
          set((state) => ({ workflows: [...state.workflows, workflow] })),
        updateWorkflow: (id, updates) =>
          set((state) => ({
            workflows: state.workflows.map((w) =>
              w.id === id ? { ...w, ...updates } : w
            ),
          })),
        deleteWorkflow: (id) =>
          set((state) => ({
            workflows: state.workflows.filter((w) => w.id !== id),
          })),

        // 知识库文件
        knowledgeFiles: [],
        setKnowledgeFiles: (files) => set({ knowledgeFiles: files }),
        addKnowledgeFile: (file) =>
          set((state) => ({
            knowledgeFiles: [file, ...state.knowledgeFiles],
          })),
        deleteKnowledgeFile: (id) =>
          set((state) => ({
            knowledgeFiles: state.knowledgeFiles.filter((f) => f.id !== id),
          })),

        // UI状态
        sidebarMode: 'agents',
        setSidebarMode: (mode) => set({ sidebarMode: mode }),

        rightSidebarMode: 'team',
        setRightSidebarMode: (mode) => set({ rightSidebarMode: mode }),

        workspaceMode: 'chat',
        setWorkspaceMode: (mode) => set({ workspaceMode: mode }),

        // 播放器状态
        isPlaying: false,
        setIsPlaying: (playing) => set({ isPlaying: playing }),
        currentTime: 0,
        setCurrentTime: (time) => set({ currentTime: time }),
        duration: 0,
        setDuration: (duration) => set({ duration }),
        volume: 1,
        setVolume: (volume) => set({ volume }),
        isMuted: false,
        setIsMuted: (muted) => set({ isMuted: muted }),

        // 选中状态
        selectedClipId: null,
        setSelectedClipId: (id) => set({ selectedClipId: id }),
        selectedTrackId: null,
        setSelectedTrackId: (id) => set({ selectedTrackId: id }),

        // 缩放级别
        timelineZoom: 1,
        setTimelineZoom: (zoom) => set({ timelineZoom: zoom }),

        // 历史记录
        history: [],
        historyIndex: -1,
        addToHistory: (project) => {
          const { history, historyIndex } = get();
          const newHistory = history.slice(0, historyIndex + 1);
          newHistory.push(project);
          set({
            history: newHistory.slice(-20),
            historyIndex: Math.min(newHistory.length - 1, 19),
          });
        },
        undo: () => {
          const { historyIndex } = get();
          if (historyIndex > 0) {
            set({ historyIndex: historyIndex - 1 });
            const { history, historyIndex: newIndex } = get();
            set({ editProject: history[newIndex] });
          }
        },
        redo: () => {
          const { history, historyIndex } = get();
          if (historyIndex < history.length - 1) {
            set({ historyIndex: historyIndex + 1 });
            set({ editProject: history[historyIndex + 1] });
          }
        },
        canUndo: () => get().historyIndex > 0,
        canRedo: () => get().historyIndex < get().history.length - 1,
      }),
      {
        name: 'video-store',
        partialize: (state) => ({
          sidebarMode: state.sidebarMode,
          rightSidebarMode: state.rightSidebarMode,
          workspaceMode: state.workspaceMode,
          timelineZoom: state.timelineZoom,
          volume: state.volume,
          isMuted: state.isMuted,
        }),
      }
    ),
    { name: 'VideoStore' }
  )
);

export default useVideoStore;
