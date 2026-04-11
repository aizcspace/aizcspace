/**
 * agent-evolution feature module
 * 导出入口：使用方只需 import { EvolutionDashboard } from '@/features/console/agent-evolution'
 */

// Main component
export { default as EvolutionDashboard } from './components/EvolutionDashboard';
export { default as AgentEvolutionPage } from './components/EvolutionDashboard';

// Sub-components (for standalone use)
export { default as EvolutionTimeline } from './components/EvolutionTimeline';
export { default as GenePool } from './components/GenePool';
export { default as MemoryGraphView } from './components/MemoryGraphView';
export { default as CapsuleList } from './components/CapsuleList';
export { default as EvoStrategySelector } from './components/EvoStrategySelector';

// Card-based strategy picker (spec: StrategySelector)
export { default as StrategySelector, StrategySelectorSkeleton } from './components/StrategySelector';

// Store
export { useEvolutionStore } from './store';

// API hooks
export {
  useEvolutionStatus,
  useEvolutionEvents,
  useEvolutionGenes,
  useEvolutionCapsules,
  useEvolutionMemory,
  useReflectionReports,
  useTriggerEvolve,
  useRecordOutcome,
  useSolidify,
  useUpdateStrategy,
  useApproveMutation,
  useRejectMutation,
  evolutionKeys,
} from './api';

// Types
export type {
  Gene,
  GeneConstraints,
  Signal,
  Mutation,
  EvolutionEvent,
  Capsule,
  MemoryNode,
  PersonalityState,
  ReflectionReport,
  OutcomeRecord,
  EvolutionStatus,
  TriggerEvolveRequest,
  TriggerEvolveResponse,
  RecordOutcomeRequest,
  SolidifyRequest,
  PaginatedResponse,
  MutationCategory,
  SignalSource,
  SignalSeverity,
  EvolveStrategy,
  EvolveMode,
  MutationStatus,
  MemoryOutcome,
  StrategyOption,
} from './types';

export { STRATEGY_OPTIONS, MUTATION_CATEGORY_LABELS, SEVERITY_LABELS } from './types';
