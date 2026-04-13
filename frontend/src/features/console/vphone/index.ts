// Virtual Phone Feature - 虚拟手机功能模块

// Components
export { VPhoneConfigPanel } from './components/VPhoneConfigPanel';
export { VPhoneControlCard } from './components/VPhoneControlCard';
export { VPhoneOperationPanel } from './components/VPhoneOperationPanel';

// Hooks
export { useVPhone } from './hooks/useVPhone';
export {
  useVPhoneDevices,
  useCreateVPhoneDevice,
  useDeleteVPhoneDevice,
  useConnectVPhoneDevice,
  useDisconnectVPhoneDevice,
} from './hooks/useVPhoneDevices';

// Services
export { AutoGLMService } from './services/autoglm';

// Types
export type {
  WorkbenchType,
  VPhoneStatus,
  VPhoneAllocationStrategy,
  VPhoneRequirement,
  WorkbenchVPhoneConfig,
  VPhonePlatformBinding,
  VirtualPhone,
  WorkbenchInfo,
  VPhoneTask,
  AutoGLMCommand,
  AutoGLMStep,
  VPhoneActivityEvent,
} from './types';
