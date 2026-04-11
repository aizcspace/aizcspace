/**
 * 页面增强 Hook
 * 为所有页面提供统一的加载、错误处理和数据刷新功能
 */

import { useState, useCallback, useEffect } from 'react';
import { useToast } from '../components/ui/toast-provider';

interface UsePageEnhancementOptions<T> {
  fetchData: () => Promise<T>;
  onSuccess?: (data: T) => void;
  onError?: (error: Error) => void;
  autoLoad?: boolean;
  refreshInterval?: number;
}

export function usePageEnhancement<T>({
  fetchData,
  onSuccess,
  onError,
  autoLoad = true,
  refreshInterval,
}: UsePageEnhancementOptions<T>) {
  const [data, setData] = useState<T | null>(null);
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<Error | null>(null);
  const { error: showError } = useToast();

  const loadData = useCallback(async () => {
    setIsLoading(true);
    setError(null);

    try {
      const result = await fetchData();
      setData(result);
      onSuccess?.(result);
    } catch (err) {
      const error = err as Error;
      setError(error);
      showError(error.message || '加载失败，请重试');
      onError?.(error);
    } finally {
      setIsLoading(false);
    }
  }, [fetchData, onSuccess, onError, showError]);

  const refresh = useCallback(() => {
    loadData();
  }, [loadData]);

  useEffect(() => {
    if (autoLoad) {
      loadData();
    }
  }, [autoLoad, loadData]);

  useEffect(() => {
    if (refreshInterval && refreshInterval > 0) {
      const timer = setInterval(() => {
        loadData();
      }, refreshInterval);

      return () => clearInterval(timer);
    }
  }, [refreshInterval, loadData]);

  return {
    data,
    isLoading,
    error,
    refresh,
    setData,
  };
}

/**
 * 表单增强 Hook
 * 为所有表单提供统一的提交、验证和错误处理功能
 */
interface UseFormEnhancementOptions<T> {
  onSubmit: (data: T) => Promise<void>;
  onSuccess?: () => void;
  onError?: (error: Error) => void;
  validate?: (data: T) => string | null;
}

export function useFormEnhancement<T>({
  onSubmit,
  onSuccess,
  onError,
  validate,
}: UseFormEnhancementOptions<T>) {
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const { success, error: showError } = useToast();

  const handleSubmit = useCallback(
    async (data: T) => {
      // 验证
      if (validate) {
        const validationError = validate(data);
        if (validationError) {
          setError(validationError);
          showError(validationError);
          return;
        }
      }

      setIsSubmitting(true);
      setError(null);

      try {
        await onSubmit(data);
        success('操作成功');
        onSuccess?.();
      } catch (err) {
        const error = err as Error;
        setError(error.message);
        showError(error.message || '操作失败，请重试');
        onError?.(error);
      } finally {
        setIsSubmitting(false);
      }
    },
    [onSubmit, onSuccess, onError, validate, success, showError]
  );

  return {
    isSubmitting,
    error,
    handleSubmit,
    setError,
  };
}

/**
 * 分页增强 Hook
 * 为所有列表页面提供统一的分页功能
 */
interface UsePaginationOptions {
  initialPage?: number;
  initialPageSize?: number;
  totalItems?: number;
}

export function usePagination({
  initialPage = 1,
  initialPageSize = 10,
  totalItems = 0,
}: UsePaginationOptions = {}) {
  const [page, setPage] = useState(initialPage);
  const [pageSize, setPageSize] = useState(initialPageSize);

  const totalPages = Math.ceil(totalItems / pageSize);

  const goToPage = useCallback((newPage: number) => {
    setPage(Math.max(1, Math.min(newPage, totalPages)));
  }, [totalPages]);

  const nextPage = useCallback(() => {
    goToPage(page + 1);
  }, [page, goToPage]);

  const prevPage = useCallback(() => {
    goToPage(page - 1);
  }, [page, goToPage]);

  const changePageSize = useCallback((newPageSize: number) => {
    setPageSize(newPageSize);
    setPage(1); // 重置到第一页
  }, []);

  return {
    page,
    pageSize,
    totalPages,
    goToPage,
    nextPage,
    prevPage,
    changePageSize,
    hasNextPage: page < totalPages,
    hasPrevPage: page > 1,
  };
}

/**
 * 搜索增强 Hook
 * 为所有搜索功能提供统一的防抖和过滤功能
 */
export function useSearch<T>(
  items: T[],
  searchFields: (keyof T)[],
  debounceMs = 300
) {
  const [searchQuery, setSearchQuery] = useState('');
  const [debouncedQuery, setDebouncedQuery] = useState('');

  useEffect(() => {
    const timer = setTimeout(() => {
      setDebouncedQuery(searchQuery);
    }, debounceMs);

    return () => clearTimeout(timer);
  }, [searchQuery, debounceMs]);

  const filteredItems = items.filter((item) => {
    if (!debouncedQuery) return true;

    const query = debouncedQuery.toLowerCase();
    return searchFields.some((field) => {
      const value = item[field];
      if (typeof value === 'string') {
        return value.toLowerCase().includes(query);
      }
      if (typeof value === 'number') {
        return value.toString().includes(query);
      }
      return false;
    });
  });

  return {
    searchQuery,
    setSearchQuery,
    filteredItems,
    isSearching: searchQuery !== debouncedQuery,
  };
}
