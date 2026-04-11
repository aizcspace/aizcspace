/**
 * Type Definitions Index
 */

export * from './api';
export * from './chat';
export * from './user';
export * from './wallet';
export * from './token';

/**
 * Common Types
 */

export type Nullable<T> = T | null;
export type Optional<T> = T | undefined;
export type Maybe<T> = T | null | undefined;

export type AsyncState<T> = {
  data: T | null;
  isLoading: boolean;
  error: string | null;
};

export type LoadingState = 'idle' | 'loading' | 'success' | 'error';

export type SortOrder = 'asc' | 'desc';

export type ThemeMode = 'light' | 'dark' | 'auto';

export type Language = 'en' | 'zh' | 'ja' | 'ko';

export type Currency = 'USD' | 'CNY' | 'JPY' | 'KRW';
