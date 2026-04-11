/**
 * EmojiPicker - 表情选择器组件
 * 用于选择表情反应
 */

import React, { useState, useRef, useEffect } from 'react';
import { X, Search } from 'lucide-react';
import { cn } from '@/lib/utils';
import { Input } from '@/components/ui/input';

interface EmojiPickerProps {
  onSelect: (emoji: string) => void;
  onClose: () => void;
}

// 常用表情分类
const emojiCategories = [
  {
    name: '常用',
    emojis: ['👍', '❤️', '😂', '😮', '😢', '🎉', '🔥', '👏', '🤔', '👎'],
  },
  {
    name: '表情',
    emojis: ['😀', '😃', '😄', '😁', '😅', '😂', '🤣', '😊', '😇', '🙂', '🙃', '😉', '😌', '😍', '🥰', '😘'],
  },
  {
    name: '手势',
    emojis: ['👍', '👎', '👌', '✌️', '🤞', '🤟', '🤘', '🤙', '👈', '👉', '👆', '👇', '☝️', '✋', '🤚', '🖐️'],
  },
  {
    name: '符号',
    emojis: ['❤️', '🧡', '💛', '💚', '💙', '💜', '🖤', '🤍', '🤎', '💔', '❣️', '💕', '💞', '💓', '💗', '💖'],
  },
  {
    name: '物品',
    emojis: ['🎉', '✨', '🎊', '🎈', '🎁', '🎀', '🏆', '📌', '📍', '🔔', '🔕', '🎵', '🎶', '🔥', '💯', '💢'],
  },
  {
    name: '食物',
    emojis: ['☕', '🍵', '🍺', '🍻', '🥂', '🍷', '🥃', '🍸', '🍹', '🍾', '🍶', '🥤', '🧃', '🧉', '🍎', '🍕'],
  },
];

export function EmojiPicker({ onSelect, onClose }: EmojiPickerProps) {
  const [searchQuery, setSearchQuery] = useState('');
  const [activeCategory, setActiveCategory] = useState('常用');
  const containerRef = useRef<HTMLDivElement>(null);

  // 点击外部关闭
  useEffect(() => {
    const handleClickOutside = (event: MouseEvent) => {
      if (containerRef.current && !containerRef.current.contains(event.target as Node)) {
        onClose();
      }
    };

    document.addEventListener('mousedown', handleClickOutside);
    return () => document.removeEventListener('mousedown', handleClickOutside);
  }, [onClose]);

  // 搜索过滤
  const filteredEmojis = searchQuery
    ? emojiCategories
        .flatMap((cat) => cat.emojis)
        .filter((emoji) => emoji.includes(searchQuery))
    : null;

  return (
    <div
      ref={containerRef}
      className={cn(
        'w-72 bg-slate-800 border border-white/10 rounded-lg shadow-xl',
        'flex flex-col overflow-hidden'
      )}
    >
      {/* Header */}
      <div className="flex items-center justify-between p-3 border-b border-white/5">
        <span className="font-medium text-white text-sm">添加反应</span>
        <button
          onClick={onClose}
          className="p-1 text-gray-400 hover:text-white hover:bg-white/10 rounded transition-colors"
        >
          <X className="w-4 h-4" />
        </button>
      </div>

      {/* Search */}
      <div className="p-2 border-b border-white/5">
        <div className="relative">
          <Search className="absolute left-2 top-1/2 -translate-y-1/2 w-4 h-4 text-gray-500" />
          <Input
            type="text"
            placeholder="搜索表情..."
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            className="pl-8 h-8 bg-slate-700 border-white/10 text-sm"
          />
        </div>
      </div>

      {/* Emoji Grid */}
      <div className="flex-1 overflow-y-auto max-h-60 p-2">
        {filteredEmojis ? (
          // 搜索结果
          <div className="grid grid-cols-8 gap-1">
            {filteredEmojis.map((emoji) => (
              <button
                key={emoji}
                onClick={() => onSelect(emoji)}
                className="w-8 h-8 flex items-center justify-center text-xl hover:bg-white/10 rounded transition-colors"
              >
                {emoji}
              </button>
            ))}
          </div>
        ) : (
          // 分类显示
          <div className="space-y-4">
            {emojiCategories.map((category) => (
              <div key={category.name}>
                <h4 className="text-xs text-gray-500 mb-2 px-1">{category.name}</h4>
                <div className="grid grid-cols-8 gap-1">
                  {category.emojis.map((emoji) => (
                    <button
                      key={emoji}
                      onClick={() => onSelect(emoji)}
                      className="w-8 h-8 flex items-center justify-center text-xl hover:bg-white/10 rounded transition-colors"
                      title={emoji}
                    >
                      {emoji}
                    </button>
                  ))}
                </div>
              </div>
            ))}
          </div>
        )}
      </div>

      {/* Categories */}
      {!filteredEmojis && (
        <div className="flex gap-1 p-2 border-t border-white/5 overflow-x-auto">
          {emojiCategories.map((category) => (
            <button
              key={category.name}
              onClick={() => setActiveCategory(category.name)}
              className={cn(
                'px-2 py-1 text-xs rounded whitespace-nowrap transition-colors',
                activeCategory === category.name
                  ? 'bg-white/20 text-white'
                  : 'text-gray-400 hover:bg-white/10 hover:text-white'
              )}
            >
              {category.name}
            </button>
          ))}
        </div>
      )}
    </div>
  );
}

export default EmojiPicker;
