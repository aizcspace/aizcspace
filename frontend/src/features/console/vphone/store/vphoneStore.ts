/**
 * VPhone Store - 虚拟手机状态管理
 */

import { create } from 'zustand';
import { vphoneApi } from '../services/vphoneApi';
import type { VirtualPhone, Task, WorkbenchType } from '../types';

interface VPhoneState {
  // 状态
  devices: VirtualPhone[];
  currentWorkbench: WorkbenchType;
  selectedDevice: VirtualPhone | null;
  isLoading: boolean;
  error: string | null;

  // Actions
  setCurrentWorkbench: (workbench: WorkbenchType) => void;
  setSelectedDevice: (device: VirtualPhone | null) => void;
  fetchDevices: () => Promise<void>;
  createDevice: (data: Parameters<typeof vphoneApi.createDevice>[0]) => Promise<void>;
  deleteDevice: (id: string) => Promise<void>;
  connectDevice: (id: string) => Promise<void>;
  disconnectDevice: (id: string) => Promise<void>;
}

export const useVPhoneStore = create<VPhoneState>((set, get) => ({
  devices: [],
  currentWorkbench: 'dev',
  selectedDevice: null,
  isLoading: false,
  error: null,

  setCurrentWorkbench: (workbench) => set({ currentWorkbench: workbench }),
  setSelectedDevice: (device) => set({ selectedDevice: device }),

  fetchDevices: async () => {
    set({ isLoading: true, error: null });
    try {
      const devices = await vphoneApi.getDevices();
      set({ devices, isLoading: false });
    } catch (error) {
      set({ error: String(error), isLoading: false });
    }
  },

  createDevice: async (data) => {
    set({ isLoading: true });
    try {
      const device = await vphoneApi.createDevice(data);
      set((state) => ({
        devices: [...state.devices, device],
        isLoading: false,
      }));
    } catch (error) {
      set({ error: String(error), isLoading: false });
      throw error;
    }
  },

  deleteDevice: async (id) => {
    set({ isLoading: true });
    try {
      await vphoneApi.deleteDevice(id);
      set((state) => ({
        devices: state.devices.filter((d) => d.id !== id),
        selectedDevice: state.selectedDevice?.id === id ? null : state.selectedDevice,
        isLoading: false,
      }));
    } catch (error) {
      set({ error: String(error), isLoading: false });
    }
  },

  connectDevice: async (id) => {
    try {
      await vphoneApi.connectDevice(id);
      await get().fetchDevices();
    } catch (error) {
      set({ error: String(error) });
    }
  },

  disconnectDevice: async (id) => {
    try {
      await vphoneApi.disconnectDevice(id);
      await get().fetchDevices();
    } catch (error) {
      set({ error: String(error) });
    }
  },
}));
