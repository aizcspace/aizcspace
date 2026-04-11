/**
 * Agent 进化 API — TanStack Query hooks
 * 路径前缀: /api/v1/agents/{agentId}/evolution/
 */

import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/services/api/client';
import type {
  EvolutionStatus,
  EvolutionEvent,
  Gene,
  Capsule,
  MemoryNode,
  ReflectionReport,
  PaginatedResponse,
  TriggerEvolveRequest,
  TriggerEvolveResponse,
  RecordOutcomeRequest,
  SolidifyRequest,
  EvolveStrategy,
} from './types';

// ============================================================
// Query Keys
// ============================================================

export const evolutionKeys = {
  all: (agentId: string) => ['evolution', agentId] as const,
  status: (agentId: string) => ['evolution', agentId, 'status'] as const,
  events: (agentId: string, page?: number) => ['evolution', agentId, 'events', page] as const,
  genes: (agentId: string) => ['evolution', agentId, 'genes'] as const,
  capsules: (agentId: string) => ['evolution', agentId, 'capsules'] as const,
  memory: (agentId: string) => ['evolution', agentId, 'memory'] as const,
  reflections: (agentId: string) => ['evolution', agentId, 'reflections'] as const,
};

// ============================================================
// API 函数（raw）
// ============================================================

const BASE = (agentId: string) => `/api/v1/agents/${agentId}/evolution`;

async function fetchStatus(agentId: string): Promise<EvolutionStatus> {
  return apiClient.get<EvolutionStatus>(`${BASE(agentId)}/status`);
}

async function fetchEvents(
  agentId: string,
  page = 1,
  pageSize = 20,
): Promise<PaginatedResponse<EvolutionEvent>> {
  return apiClient.get<PaginatedResponse<EvolutionEvent>>(
    `${BASE(agentId)}/events`,
    { page, page_size: pageSize },
  );
}

async function fetchGenes(agentId: string): Promise<Gene[]> {
  const res = await apiClient.get<{ genes: Gene[] }>(`${BASE(agentId)}/genes`);
  return res.genes ?? [];
}

async function fetchCapsules(agentId: string): Promise<Capsule[]> {
  const res = await apiClient.get<{ capsules: Capsule[] }>(`${BASE(agentId)}/capsules`);
  return res.capsules ?? [];
}

async function fetchMemory(agentId: string): Promise<MemoryNode[]> {
  const res = await apiClient.get<{ nodes: MemoryNode[] }>(`${BASE(agentId)}/memory`);
  return res.nodes ?? [];
}

async function fetchReflections(agentId: string): Promise<ReflectionReport[]> {
  const res = await apiClient.get<{ reports: ReflectionReport[] }>(
    `${BASE(agentId)}/reflections`,
  );
  return res.reports ?? [];
}

async function triggerEvolve(
  agentId: string,
  payload: TriggerEvolveRequest,
): Promise<TriggerEvolveResponse> {
  return apiClient.post<TriggerEvolveResponse>(`${BASE(agentId)}/evolve`, payload);
}

async function recordOutcome(
  agentId: string,
  eventId: string,
  payload: RecordOutcomeRequest,
): Promise<void> {
  await apiClient.post(`${BASE(agentId)}/events/${eventId}/outcome`, payload);
}

async function solidify(agentId: string, payload: SolidifyRequest): Promise<Capsule> {
  return apiClient.post<Capsule>(`${BASE(agentId)}/solidify`, payload);
}

async function updateStrategy(agentId: string, strategy: EvolveStrategy): Promise<void> {
  await apiClient.put(`${BASE(agentId)}/strategy`, { strategy });
}

async function approveMutation(agentId: string, mutationId: string): Promise<void> {
  await apiClient.post(`${BASE(agentId)}/mutations/${mutationId}/approve`, {});
}

async function rejectMutation(agentId: string, mutationId: string): Promise<void> {
  await apiClient.post(`${BASE(agentId)}/mutations/${mutationId}/reject`, {});
}

// ============================================================
// Query Hooks
// ============================================================

export function useEvolutionStatus(agentId: string) {
  return useQuery({
    queryKey: evolutionKeys.status(agentId),
    queryFn: () => fetchStatus(agentId),
    refetchInterval: 5000,
    enabled: Boolean(agentId),
  });
}

export function useEvolutionEvents(agentId: string, page = 1) {
  return useQuery({
    queryKey: evolutionKeys.events(agentId, page),
    queryFn: () => fetchEvents(agentId, page),
    enabled: Boolean(agentId),
  });
}

export function useEvolutionGenes(agentId: string) {
  return useQuery({
    queryKey: evolutionKeys.genes(agentId),
    queryFn: () => fetchGenes(agentId),
    enabled: Boolean(agentId),
  });
}

export function useEvolutionCapsules(agentId: string) {
  return useQuery({
    queryKey: evolutionKeys.capsules(agentId),
    queryFn: () => fetchCapsules(agentId),
    enabled: Boolean(agentId),
  });
}

export function useEvolutionMemory(agentId: string) {
  return useQuery({
    queryKey: evolutionKeys.memory(agentId),
    queryFn: () => fetchMemory(agentId),
    enabled: Boolean(agentId),
  });
}

export function useReflectionReports(agentId: string) {
  return useQuery({
    queryKey: evolutionKeys.reflections(agentId),
    queryFn: () => fetchReflections(agentId),
    enabled: Boolean(agentId),
  });
}

// ============================================================
// Mutation Hooks
// ============================================================

export function useTriggerEvolve(agentId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: TriggerEvolveRequest) => triggerEvolve(agentId, payload),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: evolutionKeys.all(agentId) });
    },
  });
}

export function useRecordOutcome(agentId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ eventId, payload }: { eventId: string; payload: RecordOutcomeRequest }) =>
      recordOutcome(agentId, eventId, payload),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: evolutionKeys.events(agentId) });
      queryClient.invalidateQueries({ queryKey: evolutionKeys.status(agentId) });
    },
  });
}

export function useSolidify(agentId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: SolidifyRequest) => solidify(agentId, payload),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: evolutionKeys.capsules(agentId) });
    },
  });
}

export function useUpdateStrategy(agentId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (strategy: EvolveStrategy) => updateStrategy(agentId, strategy),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: evolutionKeys.status(agentId) });
    },
  });
}

export function useApproveMutation(agentId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (mutationId: string) => approveMutation(agentId, mutationId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: evolutionKeys.events(agentId) });
    },
  });
}

export function useRejectMutation(agentId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (mutationId: string) => rejectMutation(agentId, mutationId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: evolutionKeys.events(agentId) });
    },
  });
}
