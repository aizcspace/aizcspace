/**
 * 视频工作台 - Zustand Store
 * 仅保留客户端状态（UI状态、播放器状态、选中状态、本地历史）
 * 服务端数据（projects, agents, workflows, knowledgeFiles）请使用 TanStack Query
 */

import { create } from 'zustand';
import { devtools, persist } from 'zustand/middleware';
import type {
  VideoProject,
  VideoFile,
  VideoEditProject,
} from '../types';

interface VideoState {
  // 当前项目/视频/编辑项目（客户端选择状态）
  currentProject: VideoProject | null;
  setCurrentProject: (project: VideoProject | null) => void;

  currentVideo: VideoFile | null;
  setCurrentVideo: (video: VideoFile | null) => void;

  editProject: VideoEditProject | null;
  setEditProject: (project: VideoEditProject | null) => void;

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

  // 历史记录（本地undo/redo）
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
        currentProject: null,
        setCurrentProject: (project) => set({ currentProject: project }),

        currentVideo: null,
        setCurrentVideo: (video) => set({ currentVideo: video }),

        editProject: null,
        setEditProject: (project) => set({ editProject: project }),

        sidebarMode: 'agents',
        setSidebarMode: (mode) => set({ sidebarMode: mode }),

        rightSidebarMode: 'team',
        setRightSidebarMode: (mode) => set({ rightSidebarMode: mode }),

        workspaceMode: 'chat',
        setWorkspaceMode: (mode) => set({ workspaceMode: mode }),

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

        selectedClipId: null,
        setSelectedClipId: (id) => set({ selectedClipId: id }),
        selectedTrackId: null,
        setSelectedTrackId: (id) => set({ selectedTrackId: id }),

        timelineZoom: 1,
        setTimelineZoom: (zoom) => set({ timelineZoom: zoom }),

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
