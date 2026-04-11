/**
 * SearchModal - 消息搜索模态框
 */

import React, { useState, useCallback, useEffect, useRef } from 'react';
import { Search, X, Filter, Calendar, User, Hash } from 'lucide-react';
import { useQuery } from '@tanstack/react-query';
import { cn } from '@/lib/utils';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Badge } from '@/components/ui/badge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { communityApi } from '../../services/communityApi';
import { useCommunityStore } from '../../store/communityStore';
import { SearchResults } from './SearchResults';
import type { Post } from '../../types';

interface SearchModalProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  initialQuery?: string;
}

interface SearchFilters {
  teamId?: string;
  channelId?: string;
  from?: string;
  before?: string;
  after?: string;
  hasFiles?: boolean;
}

export function SearchModal({ open, onOpenChange, initialQuery = '' }: SearchModalProps) {
  const { currentTeam, currentChannel, channels } = useCommunityStore();
  const [query, setQuery] = useState(initialQuery);
  const [activeTab, setActiveTab] = useState('messages');
  const [filters, setFilters] = useState<SearchFilters>({
    teamId: currentTeam?.id,
    channelId: currentChannel?.id,
  });
  const [showFilters, setShowFilters] = useState(false);
  const inputRef = useRef<HTMLInputElement>(null);

  // 搜索消息
  const {
    data: searchResults,
    isLoading,
    error,
    refetch,
  } = useQuery({
    queryKey: ['community', 'search', query, filters],
    queryFn: () =>
      communityApi.search.searchPosts(query, {
        teamId: filters.teamId,
        channelId: filters.channelId,
        page: 1,
        pageSize: 50,
      }),
    enabled: query.length >= 2,
    staleTime: 60 * 1000,
  });

  // 聚焦输入框
  useEffect(() => {
    if (open && inputRef.current) {
      setTimeout(() => inputRef.current?.focus(), 100);
    }
  }, [open]);

  // 处理搜索
  const handleSearch = useCallback(() => {
    if (query.length >= 2) {
      refetch();
    }
  }, [query, refetch]);

  // 键盘快捷键
  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Enter' && open) {
        handleSearch();
      }
      if (e.key === 'Escape' && open) {
        onOpenChange(false);
      }
    };

    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [open, onOpenChange, handleSearch]);

  // 高亮搜索词
  const highlightText = (text: string, query: string): React.ReactNode => {
    if (!query) return text;

    const parts = text.split(new RegExp(`(${query})`, 'gi'));
    return parts.map((part, i) =>
      part.toLowerCase() === query.toLowerCase() ? (
        <mark key={i} className="bg-yellow-500/30 text-yellow-200 rounded px-0.5">
          {part}
        </mark>
      ) : (
        part
      )
    );
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-3xl max-h-[80vh] overflow-hidden">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <Search className="w-5 h-5" />
            搜索消息
          </DialogTitle>
        </DialogHeader>

        {/* 搜索输入 */}
        <div className="space-y-4">
          <div className="flex gap-2">
            <div className="relative flex-1">
              <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-gray-500" />
              <Input
                ref={inputRef}
                value={query}
                onChange={(e) => setQuery(e.target.value)}
                placeholder="搜索消息... (至少 2 个字符)"
                className="pl-10"
                onKeyDown={(e) => e.key === 'Enter' && handleSearch()}
              />
              {query && (
                <Button
                  variant="ghost"
                  size="icon"
                  className="absolute right-1 top-1/2 -translate-y-1/2 h-6 w-6"
                  onClick={() => setQuery('')}
                >
                  <X className="w-3 h-3" />
                </Button>
              )}
            </div>
            <Button variant="outline" onClick={() => setShowFilters(!showFilters)}>
              <Filter className="w-4 h-4 mr-1" />
              筛选
            </Button>
            <Button onClick={handleSearch} disabled={query.length < 2}>
              搜索
            </Button>
          </div>

          {/* 筛选选项 */}
          {showFilters && (
            <div className="p-4 bg-slate-800/50 rounded-lg space-y-3">
              <div className="grid grid-cols-2 gap-3">
                {/* 频道筛选 */}
                <div className="space-y-1">
                  <label className="text-xs text-gray-500">频道</label>
                  <Select
                    value={filters.channelId}
                    onValueChange={(value) =>
                      setFilters({ ...filters, channelId: value })
                    }
                  >
                    <SelectTrigger>
                      <SelectValue placeholder="所有频道" />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="">所有频道</SelectItem>
                      {channels.map((channel) => (
                        <SelectItem key={channel.id} value={channel.id}>
                          #{channel.name}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </div>

                {/* 用户筛选 */}
                <div className="space-y-1">
                  <label className="text-xs text-gray-500">来自用户</label>
                  <div className="relative">
                    <User className="absolute left-2 top-1/2 -translate-y-1/2 w-4 h-4 text-gray-500" />
                    <Input
                      placeholder="@username"
                      className="pl-8"
                      value={filters.from || ''}
                      onChange={(e) =>
                        setFilters({ ...filters, from: e.target.value })
                      }
                    />
                  </div>
                </div>
              </div>

              {/* 日期筛选 */}
              <div className="grid grid-cols-2 gap-3">
                <div className="space-y-1">
                  <label className="text-xs text-gray-500">开始日期</label>
                  <div className="relative">
                    <Calendar className="absolute left-2 top-1/2 -translate-y-1/2 w-4 h-4 text-gray-500" />
                    <Input
                      type="date"
                      className="pl-8"
                      value={filters.after || ''}
                      onChange={(e) =>
                        setFilters({ ...filters, after: e.target.value })
                      }
                    />
                  </div>
                </div>
                <div className="space-y-1">
                  <label className="text-xs text-gray-500">结束日期</label>
                  <div className="relative">
                    <Calendar className="absolute left-2 top-1/2 -translate-y-1/2 w-4 h-4 text-gray-500" />
                    <Input
                      type="date"
                      className="pl-8"
                      value={filters.before || ''}
                      onChange={(e) =>
                        setFilters({ ...filters, before: e.target.value })
                      }
                    />
                  </div>
                </div>
              </div>

              {/* 清除筛选 */}
              <Button
                variant="ghost"
                size="sm"
                className="text-xs"
                onClick={() =>
                  setFilters({
                    teamId: currentTeam?.id,
                    channelId: undefined,
                  })
                }
              >
                清除筛选
              </Button>
            </div>
          )}

          {/* 搜索结果 */}
          <div className="border-t border-white/5 pt-4">
            {isLoading ? (
              <div className="text-center py-8">
                <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-primary mx-auto" />
                <p className="text-sm text-gray-500 mt-2">搜索中...</p>
              </div>
            ) : error ? (
              <div className="text-center py-8 text-red-400">
                <p>搜索失败</p>
              </div>
            ) : searchResults ? (
              <SearchResults
                posts={searchResults.posts || []}
                query={query}
                total={searchResults.total || 0}
                highlightText={highlightText}
                onPostClick={(post) => {
                  // 跳转到消息位置
                  onOpenChange(false);
                  // TODO: 实现跳转到具体消息
                }}
              />
            ) : query.length >= 2 ? (
              <div className="text-center py-8 text-gray-500">
                <Search className="w-12 h-12 mx-auto mb-3 opacity-50" />
                <p>未找到相关消息</p>
              </div>
            ) : (
              <div className="text-center py-8 text-gray-500">
                <p className="text-sm">输入关键词开始搜索</p>
                <p className="text-xs mt-1">支持搜索消息内容、用户名、频道名</p>
              </div>
            )}
          </div>
        </div>
      </DialogContent>
    </Dialog>
  );
}

export default SearchModal;
