import { useState, useEffect, useCallback } from 'react';
import {
  WorkbenchType,
  WorkbenchVPhoneConfig,
  VPhoneRequirement,
  VirtualPhone,
  VPhoneTask,
  AutoGLMCommand,
} from '../types';

// 各工作台虚拟手机需求配置
const vphoneRequirements: Record<WorkbenchType, VPhoneRequirement> = {
  dev: {
    workbench_type: 'dev',
    min_count: 0,
    recommended: 1,
    max_count: 2,
    required: false,
    use_cases: ['2FA验证', 'APP测试', '推送通知测试'],
  },
  video: {
    workbench_type: 'video',
    min_count: 1,
    recommended: 2,
    max_count: 3,
    required: true,
    use_cases: ['短视频平台运营', '扫码上传', '直播控制', '评论管理'],
  },
  quant: {
    workbench_type: 'quant',
    min_count: 2,
    recommended: 3,
    max_count: 5,
    required: true,
    use_cases: ['交易所APP操作', '资金密码验证', '2FA验证', '多账户隔离'],
  },
  ecommerce: {
    workbench_type: 'ecommerce',
    min_count: 2,
    recommended: 4,
    max_count: 8,
    required: true,
    use_cases: ['店铺管理', '扫码登录', '客服沟通', '订单处理', '多店铺运营'],
  },
};

// 模拟 API 调用
const mockFetchVPhones = async (projectId: string): Promise<VirtualPhone[]> => {
  // 模拟网络延迟
  await new Promise((resolve) => setTimeout(resolve, 300));
  return [
    {
      id: 'vp-1',
      name: 'VP-1',
      project_id: projectId,
      user_id: 'user-1',
      status: 'idle',
      phone_index: 0,
      platform: '抖音',
      ip: '192.168.1.101',
      device_model: 'Android 14',
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
    },
    {
      id: 'vp-2',
      name: 'VP-2',
      project_id: projectId,
      user_id: 'user-1',
      status: 'in_use',
      phone_index: 1,
      platform: '快手',
      ip: '192.168.1.102',
      device_model: 'Android 14',
      last_used_at: new Date().toISOString(),
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
    },
  ];
};

const mockFetchConfig = async (projectId: string): Promise<WorkbenchVPhoneConfig> => {
  await new Promise((resolve) => setTimeout(resolve, 200));
  const saved = localStorage.getItem(`vphone-config-${projectId}`);
  if (saved) {
    return JSON.parse(saved);
  }
  return {
    enabled: false,
    count: 0,
    strategy: 'round_robin',
    platform_bindings: [],
  };
};

const mockSaveConfig = async (projectId: string, config: WorkbenchVPhoneConfig): Promise<void> => {
  await new Promise((resolve) => setTimeout(resolve, 200));
  localStorage.setItem(`vphone-config-${projectId}`, JSON.stringify(config));
};

const mockExecuteCommand = async (
  phoneId: string,
  command: string
): Promise<AutoGLMCommand> => {
  await new Promise((resolve) => setTimeout(resolve, 500));
  return {
    id: `cmd-${Date.now()}`,
    phone_id: phoneId,
    command,
    natural_language: command,
    status: 'pending',
    created_at: new Date().toISOString(),
  };
};

const mockCreateTask = async (
  phoneId: string,
  type: VPhoneTask['type'],
  params: Record<string, any>
): Promise<VPhoneTask> => {
  await new Promise((resolve) => setTimeout(resolve, 300));
  return {
    id: `task-${Date.now()}`,
    phone_id: phoneId,
    type,
    params,
    status: 'pending',
    created_at: new Date().toISOString(),
  };
};

interface UseVPhoneOptions {
  workbenchType: WorkbenchType;
  projectId: string;
}

interface UseVPhoneReturn {
  // 数据
  requirement: VPhoneRequirement | null;
  vphones: VirtualPhone[];
  config: WorkbenchVPhoneConfig;
  isLoading: boolean;
  error: Error | null;

  // 操作方法
  updateConfig: (config: WorkbenchVPhoneConfig) => Promise<void>;
  refreshVPhones: () => Promise<void>;
  executeCommand: (phoneId: string, command: string) => Promise<AutoGLMCommand>;
  createTask: (phoneId: string, type: VPhoneTask['type'], params: Record<string, any>) => Promise<VPhoneTask>;
  getPhoneByIndex: (index: number) => VirtualPhone | undefined;
  getActivePhones: () => VirtualPhone[];
  getIdlePhones: () => VirtualPhone[];

  // 工具方法
  calculateCost: () => number;
  validateConfig: () => { valid: boolean; errors: string[] };
}

export function useVPhone({ workbenchType, projectId }: UseVPhoneOptions): UseVPhoneReturn {
  const [requirement, setRequirement] = useState<VPhoneRequirement | null>(null);
  const [vphones, setVphones] = useState<VirtualPhone[]>([]);
  const [config, setConfig] = useState<WorkbenchVPhoneConfig>({
    enabled: false,
    count: 0,
    strategy: 'round_robin',
    platform_bindings: [],
  });
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<Error | null>(null);

  // 初始化需求配置
  useEffect(() => {
    setRequirement(vphoneRequirements[workbenchType]);
  }, [workbenchType]);

  // 加载虚拟手机列表
  const refreshVPhones = useCallback(async () => {
    setIsLoading(true);
    setError(null);
    try {
      const phones = await mockFetchVPhones(projectId);
      setVphones(phones);
    } catch (err) {
      setError(err instanceof Error ? err : new Error('Failed to fetch vphones'));
    } finally {
      setIsLoading(false);
    }
  }, [projectId]);

  // 加载配置
  const loadConfig = useCallback(async () => {
    try {
      const cfg = await mockFetchConfig(projectId);
      setConfig(cfg);
    } catch (err) {
      console.error('Failed to load vphone config:', err);
    }
  }, [projectId]);

  // 初始化
  useEffect(() => {
    refreshVPhones();
    loadConfig();
  }, [refreshVPhones, loadConfig]);

  // 更新配置
  const updateConfig = useCallback(
    async (newConfig: WorkbenchVPhoneConfig) => {
      setIsLoading(true);
      try {
        await mockSaveConfig(projectId, newConfig);
        setConfig(newConfig);
      } catch (err) {
        setError(err instanceof Error ? err : new Error('Failed to save config'));
        throw err;
      } finally {
        setIsLoading(false);
      }
    },
    [projectId]
  );

  // 执行 AutoGLM 命令
  const executeCommand = useCallback(
    async (phoneId: string, command: string) => {
      return mockExecuteCommand(phoneId, command);
    },
    []
  );

  // 创建任务
  const createTask = useCallback(
    async (phoneId: string, type: VPhoneTask['type'], params: Record<string, any>) => {
      return mockCreateTask(phoneId, type, params);
    },
    []
  );

  // 根据索引获取手机
  const getPhoneByIndex = useCallback(
    (index: number) => {
      return vphones.find((p) => p.phone_index === index);
    },
    [vphones]
  );

  // 获取活跃手机
  const getActivePhones = useCallback(() => {
    return vphones.filter((p) => p.status === 'in_use');
  }, [vphones]);

  // 获取空闲手机
  const getIdlePhones = useCallback(() => {
    return vphones.filter((p) => p.status === 'idle');
  }, [vphones]);

  // 计算费用
  const calculateCost = useCallback(() => {
    const basePrice: Record<WorkbenchType, number> = {
      dev: 0,
      video: 49,
      quant: 69,
      ecommerce: 49,
    };
    return config.count * basePrice[workbenchType];
  }, [config.count, workbenchType]);

  // 验证配置
  const validateConfig = useCallback(() => {
    const errors: string[] = [];

    if (!requirement) {
      errors.push('Requirement not loaded');
      return { valid: false, errors };
    }

    if (config.enabled) {
      if (config.count < requirement.min_count) {
        errors.push(`Minimum ${requirement.min_count} phones required`);
      }
      if (config.count > requirement.max_count) {
        errors.push(`Maximum ${requirement.max_count} phones allowed`);
      }

      // 验证平台绑定
      if (config.strategy === 'platform_bind') {
        const bindings = config.platform_bindings || [];
        if (bindings.length !== config.count) {
          errors.push('All phones must be bound to a platform');
        }
      }
    }

    return { valid: errors.length === 0, errors };
  }, [config, requirement]);

  return {
    requirement,
    vphones,
    config,
    isLoading,
    error,
    updateConfig,
    refreshVPhones,
    executeCommand,
    createTask,
    getPhoneByIndex,
    getActivePhones,
    getIdlePhones,
    calculateCost,
    validateConfig,
  };
}

export default useVPhone;
