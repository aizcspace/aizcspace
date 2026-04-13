/**
 * VPhone Store - 虚拟手机状态管理
 * 仅保留客户端 UI 状态。设备列表等服务端数据请使用 features/console/vphone/hooks/useVPhone.ts
 */

import { create } from 'zustand';
import { devtools, persist } from 'zustand/middleware';
import type { VirtualPhone, WorkbenchType } from '../types';

interface VPhoneState {
  currentWorkbench: WorkbenchType;
  setCurrentWorkbench: (workbench: WorkbenchType) => void;

  selectedDevice: VirtualPhone | null;
  setSelectedDevice: (device: VirtualPhone | null) => void;
}

export const useVPhoneStore = create<VPhoneState>()(
  devtools(
    persist(
      (set) => ({
        currentWorkbench: 'dev',
        setCurrentWorkbench: (workbench) => set({ currentWorkbench: workbench }),

        selectedDevice: null,
        setSelectedDevice: (device) => set({ selectedDevice: device }),
      }),
      {
        name: 'vphone-store',
        partialize: (state) => ({
          currentWorkbench: state.currentWorkbench,
        }),
      }
    ),
    { name: 'VPhoneStore' }
  )
);
