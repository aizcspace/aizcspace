import { useState, useEffect, useRef, useCallback, useMemo } from 'react';
import { useLanguage } from '../../../../context/LanguageContext';
import { useQuery } from '@tanstack/react-query';
import { getLogs, LogEntry } from '../api/cliproxyApiClient';
import { RefreshCw, Download, Trash2, Search, X, Filter, AlertCircle } from 'lucide-react';

interface LogEntry {
  timestamp: string;
  level: 'trace' | 'debug' | 'info' | 'warn' | 'error' | 'fatal';
  message: string;
  source?: string;
  requestId?: string;
}

const formatTimestamp = (timestamp: string): string => {
  try {
    return new Date(timestamp).toLocaleTimeString('zh-CN', { hour12: false });
  } catch {
    return timestamp;
  }
};

export function MinerLogsPage() {
  const { isZh } = useLanguage();
  const [autoRefresh, setAutoRefresh] = useState(false);
  const [filterLevel, setFilterLevel] = useState<string>('all');
  const [searchTerm, setSearchTerm] = useState('');
  const [displayCount, setDisplayCount] = useState(100);
  const logsEndRef = useRef<HTMLDivElement>(null);

  // 使用 React Query 获取日志
  const { data: logsData, isLoading: loading, error, refetch } = useQuery({
    queryKey: ['cliproxy-logs'],
    queryFn: getLogs,
    refetchInterval: autoRefresh ? 5000 : false,
  });

  const logs = logsData?.logs || [];

  useEffect(() => {
    if (autoRefresh && logs.length > 0) {
      logsEndRef.current?.scrollIntoView({ behavior: 'smooth' });
    }
  }, [logs, autoRefresh]);


  const filteredLogs = useMemo(() => {
    return logs
      .filter(log => {
        if (filterLevel !== 'all' && log.level !== filterLevel) return false;
        if (searchTerm && !log.message.toLowerCase().includes(searchTerm.toLowerCase())) {
          return false;
        }
        return true;
      })
      .slice(-displayCount);
  }, [logs, filterLevel, searchTerm, displayCount]);

  const getLevelColor = (level: string) => {
    switch (level) {
      case 'error':
      case 'fatal':
        return 'text-red-600 bg-red-50';
      case 'warn':
        return 'text-yellow-600 bg-yellow-50';
      case 'info':
        return 'text-blue-600 bg-blue-50';
      case 'debug':
        return 'text-purple-600 bg-purple-50';
      case 'trace':
        return 'text-slate-600 bg-slate-50';
      default:
        return 'text-slate-600 bg-slate-50';
    }
  };

  const handleClearLogs = () => {
    if (confirm(isZh ? '确定要清空日志吗？' : 'Are you sure you want to clear all logs?')) {
      // TODO: 实现清空日志的 API 调用
      console.log('清空日志功能待实现');
    }
  };

  const handleExportLogs = () => {
    const logText = filteredLogs
      .map(log => `[${log.timestamp}] [${log.level.toUpperCase()}] ${log.message}`)
      .join('\n');
    const blob = new Blob([logText], { type: 'text/plain' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `miner-logs-${new Date().toISOString().split('T')[0]}.log`;
    a.click();
    URL.revokeObjectURL(url);
  };

  const loadMoreLogs = () => {
    setDisplayCount(prev => Math.min(prev + 100, logs.length));
  };

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-slate-900">
            {isZh ? '日志查看' : 'Logs Viewer'}
          </h1>
          <p className="text-sm text-slate-500 mt-1">
            {isZh ? '实时查看和过滤系统日志' : 'View and filter system logs in real-time'}
          </p>
        </div>
        <div className="flex items-center gap-3">
          <label className="flex items-center gap-2 text-sm">
            <input
              type="checkbox"
              checked={autoRefresh}
              onChange={(e) => setAutoRefresh(e.target.checked)}
              className="rounded border-slate-300"
            />
            <span className="text-slate-700">
              {isZh ? '自动刷新' : 'Auto Refresh'}
            </span>
          </label>
          <button
            onClick={() => refetch()}
            disabled={loading}
            className="px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 disabled:opacity-50 flex items-center gap-2"
          >
            <RefreshCw className={`w-4 h-4 ${loading ? 'animate-spin' : ''}`} />
            {isZh ? '刷新' : 'Refresh'}
          </button>
          <button
            onClick={handleExportLogs}
            className="px-4 py-2 bg-slate-100 text-slate-700 rounded-lg hover:bg-slate-200 flex items-center gap-2"
          >
            <Download className="w-4 h-4" />
            {isZh ? '导出' : 'Export'}
          </button>
          <button
            onClick={handleClearLogs}
            className="px-4 py-2 bg-red-100 text-red-700 rounded-lg hover:bg-red-200 flex items-center gap-2"
          >
            <Trash2 className="w-4 h-4" />
            {isZh ? '清空' : 'Clear'}
          </button>
        </div>
      </div>

      {/* Error Alert */}
      {error && (
        <div className="bg-red-50 border border-red-200 rounded-lg p-4 flex items-start gap-3">
          <AlertCircle className="w-5 h-5 text-red-600 shrink-0 mt-0.5" />
          <div className="flex-1">
            <h3 className="text-sm font-semibold text-red-800">{isZh ? '错误' : 'Error'}</h3>
            <p className="text-sm text-red-700 mt-1">
              {error instanceof Error ? error.message : String(error)}
            </p>
          </div>
        </div>
      )}

      {/* Filters */}
      <div className="bg-white p-4 rounded-lg border border-slate-200">
        <div className="flex items-center gap-4">
          <div className="flex items-center gap-2 flex-1">
            <Search className="w-4 h-4 text-slate-400" />
            <input
              type="text"
              placeholder={isZh ? '搜索日志内容...' : 'Search logs...'}
              value={searchTerm}
              onChange={(e) => setSearchTerm(e.target.value)}
              className="flex-1 px-3 py-2 border border-slate-300 rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
            />
            {searchTerm && (
              <button
                onClick={() => setSearchTerm('')}
                className="p-1 hover:bg-slate-100 rounded"
              >
                <X className="w-4 h-4 text-slate-400" />
              </button>
            )}
          </div>
          <div className="flex items-center gap-2">
            <Filter className="w-4 h-4 text-slate-400" />
            <select
              value={filterLevel}
              onChange={(e) => setFilterLevel(e.target.value)}
              className="px-3 py-2 border border-slate-300 rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
            >
              <option value="all">{isZh ? '所有级别' : 'All Levels'}</option>
              <option value="trace">TRACE</option>
              <option value="debug">DEBUG</option>
              <option value="info">INFO</option>
              <option value="warn">WARN</option>
              <option value="error">ERROR</option>
              <option value="fatal">FATAL</option>
            </select>
          </div>
        </div>
      </div>

      {/* Logs Display */}
      <div className="bg-white rounded-lg border border-slate-200 overflow-hidden">
        <div className="px-6 py-3 border-b border-slate-200 flex items-center justify-between bg-slate-50">
          <span className="text-sm font-medium text-slate-700">
            {isZh ? '日志条目' : 'Log Entries'} ({filteredLogs.length})
          </span>
          {displayCount < logs.length && (
            <button
              onClick={loadMoreLogs}
              className="text-sm text-blue-600 hover:text-blue-700"
            >
              {isZh ? '加载更多' : 'Load More'}
            </button>
          )}
        </div>
        <div className="overflow-y-auto" style={{ maxHeight: '600px' }}>
          {filteredLogs.length > 0 ? (
            <div className="font-mono text-xs">
              {filteredLogs.map((log, index) => (
                <div
                  key={index}
                  className="px-6 py-2 hover:bg-slate-50 border-b border-slate-100 flex gap-3"
                >
                  <span className="text-slate-400 shrink-0">
                    {formatTimestamp(log.timestamp)}
                  </span>
                  <span
                    className={`px-2 py-0.5 rounded text-xs font-semibold shrink-0 ${getLevelColor(log.level)}`}
                  >
                    {log.level.toUpperCase()}
                  </span>
                  {log.source && (
                    <span className="text-purple-600 shrink-0">[{log.source}]</span>
                  )}
                  <span className="text-slate-700 break-all">{log.message}</span>
                </div>
              ))}
              <div ref={logsEndRef} />
            </div>
          ) : (
            <div className="py-12 text-center text-slate-500">
              {isZh ? '暂无日志' : 'No logs available'}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
