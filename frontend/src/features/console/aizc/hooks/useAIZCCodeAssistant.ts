import { useState, useCallback } from 'react';
import { AIZCApi, CodeCompletion, CodeReviewResult } from '../services/aizcApi';
import { useAIZC } from './useAIZC';

export interface UseAIZCCodeAssistantOptions {
  workbenchType: string;
  sessionId?: string;
}

export interface UseAIZCCodeAssistantReturn {
  // 状态
  isGenerating: boolean;
  isReviewing: boolean;
  isCompleting: boolean;
  completions: CodeCompletion[];
  reviews: CodeReviewResult[];
  generatedCode: string;
  error: Error | null;

  // 操作方法
  generateCode: (description: string, filepath?: string, language?: string) => Promise<string>;
  reviewCode: (filepath: string, code: string, language: string) => Promise<CodeReviewResult[]>;
  getCompletions: (code: string, language: string, cursorPosition: number) => Promise<CodeCompletion[]>;
  explainCode: (code: string, language: string) => Promise<string>;
  clearCompletions: () => void;
  clearReviews: () => void;
  applyCompletion: (completion: CodeCompletion) => void;
}

/**
 * AIZC代码助手Hook - 专门用于代码相关功能
 */
export function useAIZCCodeAssistant(options: UseAIZCCodeAssistantOptions): UseAIZCCodeAssistantReturn {
  const { workbenchType, sessionId: externalSessionId } = options;
  const { session: aizcSession } = useAIZC({ workbenchType, autoConnect: !externalSessionId });

  const sessionId = externalSessionId || aizcSession?.session_id;

  // 状态
  const [isGenerating, setIsGenerating] = useState(false);
  const [isReviewing, setIsReviewing] = useState(false);
  const [isCompleting, setIsCompleting] = useState(false);
  const [completions, setCompletions] = useState<CodeCompletion[]>([]);
  const [reviews, setReviews] = useState<CodeReviewResult[]>([]);
  const [generatedCode, setGeneratedCode] = useState('');
  const [error, setError] = useState<Error | null>(null);

  /**
   * 生成代码
   */
  const generateCode = useCallback(
    async (description: string, filepath?: string, language?: string): Promise<string> => {
      if (!sessionId) {
        throw new Error('No active AIZC session');
      }

      setIsGenerating(true);
      setError(null);

      try {
        const result = await AIZCApi.generateCode(sessionId, {
          description,
          filepath,
          language,
        });
        setGeneratedCode(result.code);
        return result.code;
      } catch (err) {
        const error = err instanceof Error ? err : new Error('Failed to generate code');
        setError(error);
        throw error;
      } finally {
        setIsGenerating(false);
      }
    },
    [sessionId]
  );

  /**
   * 代码审查
   */
  const reviewCode = useCallback(
    async (filepath: string, code: string, language: string): Promise<CodeReviewResult[]> => {
      if (!sessionId) {
        throw new Error('No active AIZC session');
      }

      setIsReviewing(true);
      setError(null);

      try {
        const results = await AIZCApi.reviewCode(sessionId, { filepath, code, language });
        setReviews(results);
        return results;
      } catch (err) {
        const error = err instanceof Error ? err : new Error('Failed to review code');
        setError(error);
        throw error;
      } finally {
        setIsReviewing(false);
      }
    },
    [sessionId]
  );

  /**
   * 获取代码补全
   */
  const getCompletions = useCallback(
    async (code: string, language: string, cursorPosition: number): Promise<CodeCompletion[]> => {
      if (!sessionId) {
        return [];
      }

      setIsCompleting(true);

      try {
        const results = await AIZCApi.getCompletions(sessionId, code, language, cursorPosition);
        setCompletions(results);
        return results;
      } catch (err) {
        console.error('Failed to get completions:', err);
        return [];
      } finally {
        setIsCompleting(false);
      }
    },
    [sessionId]
  );

  /**
   * 解释代码
   */
  const explainCode = useCallback(
    async (code: string, language: string): Promise<string> => {
      if (!sessionId) {
        throw new Error('No active AIZC session');
      }

      setIsGenerating(true);
      setError(null);

      try {
        const result = await AIZCApi.explainCode(sessionId, code, language);
        return result.explanation;
      } catch (err) {
        const error = err instanceof Error ? err : new Error('Failed to explain code');
        setError(error);
        throw error;
      } finally {
        setIsGenerating(false);
      }
    },
    [sessionId]
  );

  /**
   * 清空补全
   */
  const clearCompletions = useCallback(() => {
    setCompletions([]);
  }, []);

  /**
   * 清空审查结果
   */
  const clearReviews = useCallback(() => {
    setReviews([]);
  }, []);

  /**
   * 应用补全
   */
  const applyCompletion = useCallback((completion: CodeCompletion) => {
    // 这里可以触发事件或调用回调来应用补全
    console.log('Applying completion:', completion);
  }, []);

  return {
    isGenerating,
    isReviewing,
    isCompleting,
    completions,
    reviews,
    generatedCode,
    error,
    generateCode,
    reviewCode,
    getCompletions,
    explainCode,
    clearCompletions,
    clearReviews,
    applyCompletion,
  };
}

export default useAIZCCodeAssistant;
