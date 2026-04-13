/**
 * 消息区域组件
 * 显示聊天消息、支持发送消息、富媒体消息
 */

import { useState, useRef, useEffect } from 'react';
import { motion, AnimatePresence } from 'framer-motion';
import {
  Send,
  Paperclip,
  Code,
  Smile,
  MoreHorizontal,
  Edit3,
  Trash2,
  CornerDownLeft,
  Bot,
  User,
  Bell,
  FileText,
  Image as ImageIcon,
  Link as LinkIcon,
  Download,
  ExternalLink,
  SmilePlus,
  AtSign,
  MessageSquare,
} from 'lucide-react';
import { useLanguage } from '@/context/LanguageContext';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { ScrollArea } from '@/components/ui/scroll-area';
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';
import { Badge } from '@/components/ui/badge';
import { Textarea } from '@/components/ui/textarea';
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from '@/components/ui/tooltip';
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from '@/components/ui/popover';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import type { Message, User as UserType, Agent, Reaction, Attachment } from '../types';
import { useCollaborationStore } from '../store/collaborationStore';
import { MOCK_MESSAGES, MOCK_CURRENT_USER, MOCK_CHANNELS } from '../mock/data';

// 格式化时间
function formatTime(timestamp: string) {
  const date = new Date(timestamp);
  return date.toLocaleTimeString('zh-CN', {
    hour: '2-digit',
    minute: '2-digit',
  });
}

// 格式化日期
function formatDate(timestamp: string) {
  const date = new Date(timestamp);
  const today = new Date();
  const yesterday = new Date(today);
  yesterday.setDate(yesterday.getDate() - 1);

  if (date.toDateString() === today.toDateString()) {
    return '今天';
  } else if (date.toDateString() === yesterday.toDateString()) {
    return '昨天';
  }
  return date.toLocaleDateString('zh-CN', {
    month: 'short',
    day: 'numeric',
  });
}

// 代码块组件
function CodeBlock({ code, language = 'typescript' }: { code: string; language?: string }) {
  const [copied, setCopied] = useState(false);

  const copyCode = () => {
    navigator.clipboard.writeText(code);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };

  return (
    <div className="relative group rounded-xl overflow-hidden bg-slate-950 border border-white/10 my-2">
      <div className="flex items-center justify-between px-4 py-2 bg-slate-900/50 border-b border-white/5">
        <span className="text-xs text-gray-400">{language}</span>
        <Button
          variant="ghost"
          size="sm"
          onClick={copyCode}
          className="h-6 px-2 text-xs text-gray-400 hover:text-white"
        >
          {copied ? '已复制' : '复制'}
        </Button>
      </div>
      <pre className="p-4 overflow-x-auto text-sm text-gray-300 font-mono">
        <code>{code}</code>
      </pre>
    </div>
  );
}

// 附件预览组件
function AttachmentPreview({ attachment }: { attachment: Attachment }) {
  const getIcon = () => {
    switch (attachment.type) {
      case 'image':
        return <ImageIcon className="w-8 h-8 text-blue-400" />;
      case 'code':
        return <Code className="w-8 h-8 text-purple-400" />;
      case 'link':
        return <LinkIcon className="w-8 h-8 text-emerald-400" />;
      default:
        return <FileText className="w-8 h-8 text-gray-400" />;
    }
  };

  if (attachment.type === 'image' && attachment.thumbnail) {
    return (
      <div className="relative group rounded-xl overflow-hidden border border-white/10 max-w-sm">
        <img
          src={attachment.thumbnail}
          alt={attachment.name}
          className="w-full h-auto"
        />
        <div className="absolute inset-0 bg-black/50 opacity-0 group-hover:opacity-100 transition-opacity flex items-center justify-center gap-2">
          <Button variant="secondary" size="sm" className="bg-white/20">
            <Download className="w-4 h-4 mr-1" />
            下载
          </Button>
        </div>
      </div>
    );
  }

  return (
    <div className="flex items-center gap-3 p-3 rounded-xl border border-white/10 bg-slate-800/30 hover:bg-slate-800/50 transition-colors max-w-sm group">
      {getIcon()}
      <div className="flex-1 min-w-0">
        <p className="text-sm text-gray-200 truncate">{attachment.name}</p>
        {attachment.size && (
          <p className="text-xs text-gray-500">{(attachment.size / 1024 / 1024).toFixed(2)} MB</p>
        )}
        {attachment.preview && (
          <p className="text-xs text-gray-400 mt-1 line-clamp-2">{attachment.preview}</p>
        )}
      </div>
      <Button
        variant="ghost"
        size="icon"
        className="opacity-0 group-hover:opacity-100 transition-opacity"
      >
        <ExternalLink className="w-4 h-4" />
      </Button>
    </div>
  );
}

// 消息反应组件
function MessageReactions({
  reactions,
  onReact,
}: {
  reactions: Reaction[];
  onReact: (emoji: string) => void;
}) {
  const emojis = ['👍', '❤️', '🎉', '🤔', '👀', '🚀'];

  return (
    <div className="flex items-center gap-1 mt-1">
      {reactions.map((reaction) => (
        <button
          key={reaction.emoji}
          onClick={() => onReact(reaction.emoji)}
          className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-white/5 hover:bg-white/10 text-xs text-gray-300 border border-white/10 transition-colors"
        >
          <span>{reaction.emoji}</span>
          <span>{reaction.count}</span>
        </button>
      ))}
      <Popover>
        <PopoverTrigger asChild>
          <button className="p-1 rounded-full hover:bg-white/10 text-gray-500 hover:text-gray-300 transition-colors">
            <SmilePlus className="w-4 h-4" />
          </button>
        </PopoverTrigger>
        <PopoverContent className="w-auto p-2 bg-slate-800 border-white/10">
          <div className="flex gap-1">
            {emojis.map((emoji) => (
              <button
                key={emoji}
                onClick={() => onReact(emoji)}
                className="p-2 hover:bg-white/10 rounded-lg text-lg transition-colors"
              >
                {emoji}
              </button>
            ))}
          </div>
        </PopoverContent>
      </Popover>
    </div>
  );
}

// 单条消息组件
function MessageItem({
  message,
  isGrouped,
  currentUserId,
  onReact,
}: {
  message: Message;
  isGrouped: boolean;
  currentUserId: string;
  onReact: (messageId: string, emoji: string) => void;
}) {
  const { isZh } = useLanguage();
  const isAgent = message.sender.type === 'agent';
  const isSystem = message.type === 'system';
  const isOwn = message.sender.id === currentUserId;

  const getMessageStyle = () => {
    if (isSystem) {
      return 'bg-slate-800/30 border border-white/5 text-gray-400';
    }
    if (isAgent) {
      return 'bg-gradient-to-br from-purple-500/10 to-blue-500/10 border border-purple-500/20';
    }
    if (isOwn) {
      return 'bg-gradient-to-br from-blue-500/20 to-cyan-500/20 border border-blue-500/20';
    }
    return 'bg-slate-800/50 border border-white/10';
  };

  const getAvatar = () => {
    if (message.sender.avatar) {
      return (
        <Avatar className="w-10 h-10">
          <AvatarImage src={message.sender.avatar} />
          <AvatarFallback className="bg-gradient-to-br from-blue-500 to-purple-500 text-white">
            {message.sender.displayName.charAt(0)}
          </AvatarFallback>
        </Avatar>
      );
    }
    return (
      <div className="w-10 h-10 rounded-full bg-gradient-to-br from-blue-500 to-purple-500 flex items-center justify-center text-white font-medium">
        {message.sender.displayName.charAt(0)}
      </div>
    );
  };

  const getSenderBadge = () => {
    if (isAgent) {
      return (
        <Badge variant="secondary" className="bg-purple-500/20 text-purple-300 border-purple-500/30 text-xs">
          <Bot className="w-3 h-3 mr-1" />
          AI
        </Badge>
      );
    }
    if (isSystem) {
      return (
        <Badge variant="secondary" className="bg-gray-500/20 text-gray-300 border-gray-500/30 text-xs">
          <Bell className="w-3 h-3 mr-1" />
          系统
        </Badge>
      );
    }
    return null;
  };

  if (isSystem) {
    return (
      <div className="flex items-center justify-center py-4">
        <div className="flex items-center gap-2 px-4 py-2 rounded-full bg-slate-800/50 border border-white/10 text-sm text-gray-400">
          <Bell className="w-4 h-4" />
          <span>{message.content}</span>
          <span className="text-xs text-gray-500">{formatTime(message.timestamp)}</span>
        </div>
      </div>
    );
  }

  return (
    <motion.div
      initial={{ opacity: 0, y: 10 }}
      animate={{ opacity: 1, y: 0 }}
      className={`group flex gap-3 px-4 py-2 hover:bg-white/[0.02] transition-colors ${
        isGrouped ? 'mt-1' : 'mt-4'
      }`}
    >
      {/* 头像 */}
      <div className="flex-shrink-0">
        {!isGrouped ? (
          getAvatar()
        ) : (
          <div className="w-10 text-center text-xs text-gray-500 opacity-0 group-hover:opacity-100 transition-opacity">
            {formatTime(message.timestamp)}
          </div>
        )}
      </div>

      {/* 内容 */}
      <div className="flex-1 min-w-0">
        {!isGrouped && (
          <div className="flex items-center gap-2 mb-1">
            <span className="font-medium text-gray-200">{message.sender.displayName}</span>
            {getSenderBadge()}
            <span className="text-xs text-gray-500">{formatTime(message.timestamp)}</span>
            {message.editedAt && (
              <span className="text-xs text-gray-600">(已编辑)</span>
            )}
          </div>
        )}

        {/* 消息内容 */}
        <div className={`inline-block max-w-full rounded-2xl px-4 py-2 ${getMessageStyle()}`}>
          {message.type === 'code' ? (
            <CodeBlock code={message.content} />
          ) : (
            <p className="text-gray-200 whitespace-pre-wrap">{message.content}</p>
          )}
        </div>

        {/* 附件 */}
        {message.attachments && message.attachments.length > 0 && (
          <div className="mt-2 space-y-2">
            {message.attachments.map((attachment) => (
              <AttachmentPreview key={attachment.id} attachment={attachment} />
            ))}
          </div>
        )}

        {/* 反应 */}
        {message.reactions && message.reactions.length > 0 && (
          <MessageReactions
            reactions={message.reactions}
            onReact={(emoji) => onReact(message.id, emoji)}
          />
        )}
      </div>

      {/* 操作菜单 */}
      <div className="opacity-0 group-hover:opacity-100 transition-opacity">
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button variant="ghost" size="icon" className="h-8 w-8">
              <MoreHorizontal className="w-4 h-4" />
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end" className="bg-slate-800 border-white/10">
            <DropdownMenuItem className="text-gray-200">
              <CornerDownLeft className="w-4 h-4 mr-2" />
              回复
            </DropdownMenuItem>
            <DropdownMenuItem className="text-gray-200">
              <Edit3 className="w-4 h-4 mr-2" />
              编辑
            </DropdownMenuItem>
            <DropdownMenuSeparator className="bg-white/10" />
            <DropdownMenuItem className="text-red-400">
              <Trash2 className="w-4 h-4 mr-2" />
              删除
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </div>
    </motion.div>
  );
}

// 日期分隔线
function DateDivider({ date }: { date: string }) {
  return (
    <div className="flex items-center justify-center py-4">
      <div className="flex-1 h-px bg-gradient-to-r from-transparent via-white/10 to-transparent" />
      <span className="px-4 text-xs text-gray-500 font-medium">{date}</span>
      <div className="flex-1 h-px bg-gradient-to-r from-transparent via-white/10 to-transparent" />
    </div>
  );
}

// 消息输入组件
function MessageInput({
  currentChannel,
  onSend,
}: {
  currentChannel: typeof MOCK_CHANNELS[0] | null;
  onSend: (content: string) => void;
}) {
  const { isZh } = useLanguage();
  const [message, setMessage] = useState('');
  const [isTyping, setIsTyping] = useState(false);
  const textareaRef = useRef<HTMLTextAreaElement>(null);

  const handleSend = () => {
    if (!message.trim()) return;
    onSend(message.trim());
    setMessage('');
    setIsTyping(false);
  };

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault();
      handleSend();
    }
  };

  // 自动调整高度
  useEffect(() => {
    if (textareaRef.current) {
      textareaRef.current.style.height = 'auto';
      textareaRef.current.style.height = `${Math.min(
        textareaRef.current.scrollHeight,
        200
      )}px`;
    }
  }, [message]);

  return (
    <div className="p-4 border-t border-white/10 bg-slate-900/50">
      {/* 输入框 */}
      <div className="flex items-end gap-2 p-3 rounded-2xl border border-white/10 bg-slate-800/50 focus-within:border-blue-500/50 focus-within:bg-slate-800 transition-all">
        <TooltipProvider>
          <Tooltip>
            <TooltipTrigger asChild>
              <Button variant="ghost" size="icon" className="h-9 w-9 text-gray-400 hover:text-gray-200">
                <Paperclip className="w-5 h-5" />
              </Button>
            </TooltipTrigger>
            <TooltipContent>添加附件</TooltipContent>
          </Tooltip>
        </TooltipProvider>

        <Textarea
          ref={textareaRef}
          value={message}
          onChange={(e) => {
            setMessage(e.target.value);
            setIsTyping(e.target.value.length > 0);
          }}
          onKeyDown={handleKeyDown}
          placeholder={
            currentChannel
              ? isZh
                ? `在 #${currentChannel.name} 中发送消息...`
                : `Message #${currentChannel.name}...`
              : isZh
              ? '发送消息...'
              : 'Send a message...'
          }
          className="flex-1 min-h-[44px] max-h-[200px] border-0 bg-transparent text-gray-200 placeholder:text-gray-500 resize-none focus-visible:ring-0 focus-visible:ring-offset-0"
        />

        <TooltipProvider>
          <Tooltip>
            <TooltipTrigger asChild>
              <Button variant="ghost" size="icon" className="h-9 w-9 text-gray-400 hover:text-gray-200">
                <Code className="w-5 h-5" />
              </Button>
            </TooltipTrigger>
            <TooltipContent>代码块</TooltipContent>
          </Tooltip>
        </TooltipProvider>

        <TooltipProvider>
          <Tooltip>
            <TooltipTrigger asChild>
              <Button variant="ghost" size="icon" className="h-9 w-9 text-gray-400 hover:text-gray-200">
                <Smile className="w-5 h-5" />
              </Button>
            </TooltipTrigger>
            <TooltipContent>表情</TooltipContent>
          </Tooltip>
        </TooltipProvider>

        <TooltipProvider>
          <Tooltip>
            <TooltipTrigger asChild>
              <Button
                variant="ghost"
                size="icon"
                onClick={handleSend}
                disabled={!isTyping}
                className={`h-9 w-9 transition-all ${
                  isTyping
                    ? 'bg-gradient-to-r from-blue-500 to-purple-500 text-white hover:from-blue-600 hover:to-purple-600'
                    : 'text-gray-500'
                }`}
              >
                <Send className="w-5 h-5" />
              </Button>
            </TooltipTrigger>
            <TooltipContent>发送</TooltipContent>
          </Tooltip>
        </TooltipProvider>
      </div>

      {/* 提示文字 */}
      <div className="flex items-center justify-between mt-2 px-1">
        <p className="text-xs text-gray-500">
          {isZh
            ? '按 Enter 发送，Shift + Enter 换行'
            : 'Press Enter to send, Shift + Enter for new line'}
        </p>
        <p className="text-xs text-gray-500">
          {isZh ? '使用 @ 提及成员，# 引用频道' : 'Use @ to mention, # for channels'}
        </p>
      </div>
    </div>
  );
}

// 主组件
export function MessageArea() {
  const { isZh } = useLanguage();
  const [messages, setMessages] = useState<Message[]>(MOCK_MESSAGES['channel-1'] || []);
  const currentChannelId = useCollaborationStore((state) => state.currentChannelId);
  const currentChannel = MOCK_CHANNELS.find((c) => c.id === currentChannelId) || null;
  const scrollRef = useRef<HTMLDivElement>(null);

  // 当频道切换时更新消息（实际应用应使用 TanStack Query）
  useEffect(() => {
    if (currentChannelId) {
      setMessages(MOCK_MESSAGES[currentChannelId] || []);
    }
  }, [currentChannelId]);

  // 滚动到底部
  useEffect(() => {
    if (scrollRef.current) {
      scrollRef.current.scrollTop = scrollRef.current.scrollHeight;
    }
  }, [messages]);

  const handleSendMessage = (content: string) => {
    if (!currentChannelId) return;
    const newMessage: Message = {
      id: `msg-${Date.now()}`,
      channelId: currentChannelId,
      type: 'user',
      content,
      sender: MOCK_CURRENT_USER,
      timestamp: new Date().toISOString(),
    };
    setMessages((prev) => [...prev, newMessage]);
  };

  const handleAddReaction = (messageId: string, emoji: string) => {
    setMessages((prev) =>
      prev.map((msg) => {
        if (msg.id !== messageId) return msg;
        const existing = msg.reactions?.find((r) => r.emoji === emoji);
        if (existing) {
          const alreadyReacted = existing.users.includes(MOCK_CURRENT_USER.id);
          return {
            ...msg,
            reactions: msg.reactions!.map((r) =>
              r.emoji === emoji
                ? {
                    ...r,
                    count: alreadyReacted ? r.count - 1 : r.count + 1,
                    users: alreadyReacted
                      ? r.users.filter((u) => u !== MOCK_CURRENT_USER.id)
                      : [...r.users, MOCK_CURRENT_USER.id],
                  }
                : r
            ),
          };
        }
        return {
          ...msg,
          reactions: [
            ...(msg.reactions || []),
            { emoji, count: 1, users: [MOCK_CURRENT_USER.id] },
          ],
        };
      })
    );
  };

  // 按日期分组消息
  const groupedMessages = messages.reduce((acc, message, index) => {
    const date = formatDate(message.timestamp);
    const prevMessage = messages[index - 1];
    const isGrouped =
      prevMessage &&
      prevMessage.sender.id === message.sender.id &&
      new Date(message.timestamp).getTime() - new Date(prevMessage.timestamp).getTime() < 300000; // 5分钟内

    if (!acc[date]) {
      acc[date] = [];
    }
    acc[date].push({ message, isGrouped });
    return acc;
  }, {} as Record<string, { message: Message; isGrouped: boolean }[]>);

  if (!currentChannel) {
    return (
      <div className="flex-1 flex flex-col items-center justify-center text-gray-500">
        <div className="w-16 h-16 rounded-2xl bg-slate-800/50 border border-white/10 flex items-center justify-center mb-4">
          <MessageSquare className="w-8 h-8" />
        </div>
        <p className="text-lg font-medium">{isZh ? '选择一个频道开始聊天' : 'Select a channel to start chatting'}</p>
      </div>
    );
  }

  return (
    <div className="flex-1 flex flex-col min-w-0 bg-slate-900/20">
      {/* 频道头部 */}
      <div className="flex items-center justify-between px-4 py-3 border-b border-white/10 bg-slate-900/50">
        <div className="flex items-center gap-3">
          <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-blue-500/20 to-purple-500/20 border border-white/10 flex items-center justify-center">
            <span className="text-lg font-bold text-blue-400">#</span>
          </div>
          <div>
            <h2 className="font-semibold text-gray-200">{currentChannel.displayName}</h2>
            <p className="text-xs text-gray-500">{currentChannel.description}</p>
          </div>
        </div>
        <div className="flex items-center gap-2">
          <Button variant="ghost" size="sm" className="text-gray-400 hover:text-gray-200">
            <User className="w-4 h-4 mr-2" />
            {isZh ? '成员' : 'Members'}
          </Button>
        </div>
      </div>

      {/* 消息列表 */}
      <ScrollArea ref={scrollRef} className="flex-1">
        <div className="pb-4">
          {Object.entries(groupedMessages).map(([date, dateMessages]) => (
            <div key={date}>
              <DateDivider date={date} />
              {dateMessages.map(({ message, isGrouped }) => (
                <MessageItem
                  key={message.id}
                  message={message}
                  isGrouped={isGrouped}
                  currentUserId={MOCK_CURRENT_USER.id}
                  onReact={handleAddReaction}
                />
              ))}
            </div>
          ))}
        </div>
      </ScrollArea>

      {/* 输入区域 */}
      <MessageInput currentChannel={currentChannel} onSend={handleSendMessage} />
    </div>
  );
}
