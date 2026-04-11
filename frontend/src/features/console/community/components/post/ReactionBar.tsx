/**
 * ReactionBar - 消息反应栏组件
 * 显示和添加表情反应
 */

import React from 'react';
import { Plus } from 'lucide-react';
import { cn } from '@/lib/utils';

interface ReactionGroup {
  emoji: string;
  count: number;
  hasCurrentUser: boolean;
}

interface ReactionBarProps {
  reactions: [string, { count: number; hasCurrentUser: boolean }][];
  onReact: (emoji: string) => void;
  onOpenPicker: () => void;
}

export function ReactionBar({ reactions, onReact, onOpenPicker }: ReactionBarProps) {
  return (
    <div className="flex flex-wrap gap-1.5 mt-2">
      {reactions.map(([emoji, { count, hasCurrentUser }]) => (
        <button
          key={emoji}
          onClick={() => onReact(emoji)}
          className={cn(
            'flex items-center gap-1 px-2 py-1 rounded-full text-sm border transition-all',
            hasCurrentUser
              ? 'bg-blue-500/20 border-blue-500/50 text-blue-400 hover:bg-blue-500/30'
              : 'bg-white/5 border-white/10 text-gray-300 hover:bg-white/10 hover:border-white/20'
          )}
          title={hasCurrentUser ? '点击移除反应' : '点击添加反应'}
        >
          <span className="text-base">{emoji}</span>
          <span className={cn(
            'text-xs font-medium',
            hasCurrentUser ? 'text-blue-400' : 'text-gray-400'
          )}>
            {count}
          </span>
        </button>
      ))}

      {/* 添加反应按钮 */}
      <button
        onClick={onOpenPicker}
        className={cn(
          'flex items-center justify-center w-7 h-7 rounded-full',
          'bg-white/5 border border-white/10 text-gray-400',
          'hover:bg-white/10 hover:border-white/20 hover:text-white',
          'transition-all'
        )}
        title="添加反应"
      >
        <Plus className="w-3.5 h-3.5" />
      </button>
    </div>
  );
}

export default ReactionBar;
