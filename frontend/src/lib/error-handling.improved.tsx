/**
 * 错误处理库 - 改进版
 * 完整实现错误监控和上报
 */

import React from 'react';
import { useToast } from '@/components/ui/use-toast';

interface ErrorContext {
  userId?: string;
  page?: string;
  action?: string;
  [key: string]: any;
}

interface ErrorReport {
  message: string;
  stack?: string;
  context?: ErrorContext;
  timestamp: string;
  userAgent: string;
  url: string;
  severity: 'low' | 'medium' | 'high' | 'critical';
}

/**
 * 上报错误到监控服务
 */
export async function reportError(
  error: Error,
  context?: ErrorContext,
  severity: 'low' | 'medium' | 'high' | 'critical' = 'medium'
) {
  const token = localStorage.getItem('access_token');

  const errorReport: ErrorReport = {
    message: error.message,
    stack: error.stack,
    context,
    timestamp: new Date().toISOString(),
    userAgent: navigator.userAgent,
    url: window.location.href,
    severity,
  };

  try {
    const response = await fetch('/v2/monitoring/errors', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        ...(token && { 'Authorization': `Bearer ${token}` }),
      },
      body: JSON.stringify(errorReport),
    });

    if (!response.ok) {
      console.error('Failed to report error:', response.statusText);
    }
  } catch (reportError) {
    console.error('Error reporting failed:', reportError);
  }
}

/**
 * 全局错误处理 Hook
 */
export function useErrorHandler() {
  const { toast } = useToast();

  const handleError = (error: Error, context?: ErrorContext) => {
    // 确定严重程度
    let severity: 'low' | 'medium' | 'high' | 'critical' = 'medium';
    if (error.message.includes('Network')) severity = 'high';
    if (error.message.includes('Authentication')) severity = 'high';
    if (error.message.includes('Database')) severity = 'critical';

    // 上报错误
    reportError(error, context, severity);

    // 显示用户友好的错误提示
    toast({
      title: '错误',
      description: error.message || '操作失败，请稍后重试',
      variant: 'destructive',
    });
  };

  return { handleError };
}

/**
 * 捕获未处理的 Promise 拒绝
 */
export function setupGlobalErrorHandlers() {
  window.addEventListener('unhandledrejection', (event) => {
    const error = event.reason instanceof Error ? event.reason : new Error(String(event.reason));
    reportError(error, { type: 'unhandledRejection' }, 'high');
  });

  window.addEventListener('error', (event) => {
    reportError(event.error, { type: 'globalError' }, 'high');
  });
}

/**
 * 错误边界组件
 */
export class ErrorBoundary extends React.Component<
  { children: React.ReactNode },
  { hasError: boolean; error?: Error }
> {
  constructor(props: { children: React.ReactNode }) {
    super(props);
    this.state = { hasError: false };
  }

  static getDerivedStateFromError(error: Error) {
    return { hasError: true, error };
  }

  componentDidCatch(error: Error, errorInfo: React.ErrorInfo) {
    reportError(error, {
      type: 'errorBoundary',
      componentStack: errorInfo.componentStack,
    }, 'high');
  }

  render() {
    if (this.state.hasError) {
      return (
        <div className="flex flex-col items-center justify-center min-h-screen bg-gray-50">
          <h1 className="text-2xl font-bold mb-4">Something went wrong</h1>
          <p className="text-gray-600 mb-6">{this.state.error?.message}</p>
          <button
            onClick={() => window.location.reload()}
            className="px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700"
          >
            Reload Page
          </button>
        </div>
      );
    }

    return this.props.children;
  }
}
