// OpenClaw React Query Hooks
// Provides data fetching and mutations for OpenClaw plugin management

import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  openclawApi,
  OpenClawPlugin,
  Task,
  PluginFilter,
  TaskFilter,
  RegisterPluginRequest,
  SubmitTaskRequest,
  SubmitTaskResultRequest,
  HeartbeatRequest,
} from '@/services/api/openclaw';
import { toast } from '@/hooks/use-toast';

// Query keys
export const openclawKeys = {
  all: ['openclaw'] as const,
  plugins: () => [...openclawKeys.all, 'plugins'] as const,
  plugin: (id: string) => [...openclawKeys.plugins(), id] as const,
  tasks: () => [...openclawKeys.all, 'tasks'] as const,
  task: (id: string) => [...openclawKeys.tasks(), id] as const,
  discovery: () => [...openclawKeys.all, 'discovery'] as const,
};

// Get all plugins
export function usePlugins(filters?: PluginFilter) {
  return useQuery({
    queryKey: openclawKeys.plugins(),
    queryFn: async () => {
      const response = await openclawApi.listPlugins(filters);
      return response.data;
    },
  });
}

// Get a single plugin
export function usePlugin(pluginId: string) {
  return useQuery({
    queryKey: openclawKeys.plugin(pluginId),
    queryFn: async () => {
      const response = await openclawApi.getPlugin(pluginId);
      return response.data;
    },
    enabled: !!pluginId,
  });
}

// Get all tasks
export function useTasks(filters?: TaskFilter) {
  return useQuery({
    queryKey: openclawKeys.tasks(),
    queryFn: async () => {
      const response = await openclawApi.listTasks(filters);
      return response.data;
    },
  });
}

// Get a single task
export function useTask(taskId: string) {
  return useQuery({
    queryKey: openclawKeys.task(taskId),
    queryFn: async () => {
      const response = await openclawApi.getTask(taskId);
      return response.data;
    },
    enabled: !!taskId,
  });
}

// Discover available plugins
export function usePluginDiscovery(taskType?: string) {
  return useQuery({
    queryKey: openclawKeys.discovery(),
    queryFn: async () => {
      const response = await openclawApi.discoverPlugins(taskType as any);
      return response.data;
    },
  });
}

// Register a new plugin
export function useRegisterPlugin() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: RegisterPluginRequest) => {
      const response = await openclawApi.registerPlugin(data);
      return response.data;
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: openclawKeys.plugins() });
      toast({
        title: 'Plugin registered',
        description: 'Your OpenClaw plugin has been registered successfully.',
      });
    },
    onError: (error: Error) => {
      toast({
        title: 'Registration failed',
        description: error.message,
        variant: 'destructive',
      });
    },
  });
}

// Connect a plugin
export function useConnectPlugin() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (pluginId: string) => {
      await openclawApi.connectPlugin(pluginId);
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: openclawKeys.plugins() });
      toast({
        title: 'Plugin connected',
        description: 'The plugin is now connected and ready to accept tasks.',
      });
    },
    onError: (error: Error) => {
      toast({
        title: 'Connection failed',
        description: error.message,
        variant: 'destructive',
      });
    },
  });
}

// Disconnect a plugin
export function useDisconnectPlugin() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async ({ pluginId, reason }: { pluginId: string; reason?: string }) => {
      await openclawApi.disconnectPlugin(pluginId, reason);
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: openclawKeys.plugins() });
      toast({
        title: 'Plugin disconnected',
        description: 'The plugin has been disconnected.',
      });
    },
    onError: (error: Error) => {
      toast({
        title: 'Disconnection failed',
        description: error.message,
        variant: 'destructive',
      });
    },
  });
}

// Unregister a plugin
export function useUnregisterPlugin() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (pluginId: string) => {
      await openclawApi.unregisterPlugin(pluginId);
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: openclawKeys.plugins() });
      toast({
        title: 'Plugin unregistered',
        description: 'The plugin has been removed from the system.',
      });
    },
    onError: (error: Error) => {
      toast({
        title: 'Unregister failed',
        description: error.message,
        variant: 'destructive',
      });
    },
  });
}

// Submit a task
export function useSubmitTask() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: SubmitTaskRequest) => {
      const response = await openclawApi.submitTask(data);
      return response.data;
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: openclawKeys.tasks() });
      toast({
        title: 'Task submitted',
        description: 'Your task has been submitted for execution.',
      });
    },
    onError: (error: Error) => {
      toast({
        title: 'Submission failed',
        description: error.message,
        variant: 'destructive',
      });
    },
  });
}

// Cancel a task
export function useCancelTask() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (taskId: string) => {
      await openclawApi.cancelTask(taskId);
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: openclawKeys.tasks() });
      toast({
        title: 'Task cancelled',
        description: 'The task has been cancelled.',
      });
    },
    onError: (error: Error) => {
      toast({
        title: 'Cancellation failed',
        description: error.message,
        variant: 'destructive',
      });
    },
  });
}

// Submit task result
export function useSubmitTaskResult() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async ({ taskId, data }: { taskId: string; data: SubmitTaskResultRequest }) => {
      await openclawApi.submitTaskResult(taskId, data);
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: openclawKeys.tasks() });
    },
    onError: (error: Error) => {
      toast({
        title: 'Failed to submit result',
        description: error.message,
        variant: 'destructive',
      });
    },
  });
}

// Send heartbeat
export function useSendHeartbeat() {
  return useMutation({
    mutationFn: async ({ pluginId, data }: { pluginId: string; data: HeartbeatRequest }) => {
      const response = await openclawApi.sendHeartbeat(pluginId, data);
      return response.data;
    },
    onError: (error: Error) => {
      console.error('Heartbeat failed:', error);
    },
  });
}
