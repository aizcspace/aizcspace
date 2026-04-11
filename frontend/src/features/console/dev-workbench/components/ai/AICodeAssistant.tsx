import { useState, useCallback, useEffect, useRef } from 'react';
import {
  Sparkles,
  Wand2,
  Bug,
  FileText,
  MessageSquare,
  Send,
  Loader2,
  CheckCircle,
  AlertCircle,
  Lightbulb,
  Code2,
  X,
  ChevronRight,
  ChevronDown,
  RefreshCw,
  Power,
  Bot,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { ScrollArea } from '@/components/ui/scroll-area';
import { Badge } from '@/components/ui/badge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { useAIZC, useAIZCCodeAssistant } from '../../../aizc';
import { useLanguage } from '@/context/LanguageContext';
import { cn } from '@/lib/utils';

interface ChatMessage {
  id: string;
  role: 'user' | 'assistant' | 'system';
  content: string;
  timestamp: Date;
}

interface AICodeAssistantProps {
  workbenchType?: string;
}

export function AICodeAssistant({ workbenchType = 'dev' }: AICodeAssistantProps) {
  const { isZh } = useLanguage();
  const [activeTab, setActiveTab] = useState('chat');
  const [chatInput, setChatInput] = useState('');
  const [expandedReviews, setExpandedReviews] = useState<Set<number>>(new Set());
  const messagesEndRef = useRef<HTMLDivElement>(null);

  // AIZC Hooks
  const {
    session,
    isLoading,
    isConnected,
    isStreaming,
    error: aizcError,
    messages,
    currentStreamingMessage,
    connect,
    disconnect,
    sendStreamMessage,
    cancelStream,
    clearMessages,
    regenerateResponse,
  } = useAIZC({
    workbenchType,
    autoConnect: false,
  });

  const {
    isGenerating,
    isReviewing,
    completions,
    reviews,
    generateCode,
    reviewCode,
    clearCompletions,
    clearReviews,
  } = useAIZCCodeAssistant({
    workbenchType,
    sessionId: session?.session_id,
  });

  // 自动滚动到最新消息
  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, [messages, currentStreamingMessage]);

  // 自动连接（当组件挂载时）
  useEffect(() => {
    if (!session && !isLoading) {
      connect().catch(console.error);
    }

    return () => {
      if (session) {
        disconnect();
      }
    };
  }, []);

  const handleSendMessage = useCallback(async () => {
    if (!chatInput.trim() || isLoading || isStreaming) return;

    const message = chatInput;
    setChatInput('');

    try {
      await sendStreamMessage(message);
    } catch (error) {
      console.error('Failed to send message:', error);
    }
  }, [chatInput, isLoading, isStreaming, sendStreamMessage]);

  const toggleReview = (reviewId: number) => {
    setExpandedReviews((prev) => {
      const newSet = new Set(prev);
      if (newSet.has(reviewId)) {
        newSet.delete(reviewId);
      } else {
        newSet.add(reviewId);
      }
      return newSet;
    });
  };

  const getSeverityIcon = (severity: string) => {
    switch (severity) {
      case 'error':
        return <AlertCircle className="w-4 h-4 text-red-400" />;
      case 'warning':
        return <AlertCircle className="w-4 h-4 text-yellow-400" />;
      case 'info':
        return <Lightbulb className="w-4 h-4 text-blue-400" />;
      default:
        return null;
    }
  };

  const getSeverityBadge = (severity: string) => {
    const styles: Record<string, string> = {
      error: 'bg-red-500/20 text-red-400 border-red-500/30',
      warning: 'bg-yellow-500/20 text-yellow-400 border-yellow-500/30',
      info: 'bg-blue-500/20 text-blue-400 border-blue-500/30',
    };
    return (
      <Badge variant="outline" className={`text-xs ${styles[severity] || styles.info}`}>
        {severity}
      </Badge>
    );
  };

  const getCategoryBadge = (category: string) => {
    const styles: Record<string, string> = {
      security: 'bg-red-500/10 text-red-400',
      performance: 'bg-orange-500/10 text-orange-400',
      style: 'bg-purple-500/10 text-purple-400',
      best_practice: 'bg-green-500/10 text-green-400',
    };
    return (
      <Badge variant="outline" className={`text-xs ${styles[category] || styles.best_practice}`}>
        {category.replace('_', ' ')}
      </Badge>
    );
  };

  // 格式化消息时间
  const formatTime = (timestamp?: number) => {
    if (!timestamp) return '';
    return new Date(timestamp).toLocaleTimeString(isZh ? 'zh-CN' : 'en-US', {
      hour: '2-digit',
      minute: '2-digit',
    });
  };

  return (
    <div className="h-full flex flex-col bg-slate-900 border-l border-slate-800">
      {/* Header */}
      <div className="flex items-center justify-between p-3 border-b border-slate-800">
        <div className="flex items-center gap-2">
          <Bot className="w-5 h-5 text-purple-400" />
          <span className="font-medium text-slate-200">
            {isZh ? 'AI 助手' : 'AI Assistant'}
          </span>
          <Badge
            variant={isConnected ? 'default' : 'secondary'}
            className={cn(
              'text-xs cursor-pointer',
              isConnected && 'bg-green-500/20 text-green-400 hover:bg-green-500/30'
            )}
            onClick={() => isConnected ? disconnect() : connect()}
          >
            {isConnected ? (isZh ? '已连接' : 'Connected') : (isZh ? '未连接' : 'Disconnected')}
          </Badge>
        </div>
        {session && (
          <div className="flex items-center gap-1">
            <span className="text-xs text-slate-500">{session.selected_model}</span>
          </div>
        )}
      </div>

      {/* Error Alert */}
      {aizcError && (
        <Alert variant="destructive" className="m-3 py-2">
          <AlertCircle className="w-4 h-4" />
          <AlertDescription className="text-xs">
            {aizcError.message}
          </AlertDescription>
          <Button
            variant="ghost"
            size="sm"
            className="h-6 w-6 p-0 ml-2"
            onClick={() => connect()}
          >
            <RefreshCw className="w-3 h-3" />
          </Button>
        </Alert>
      )}

      <Tabs value={activeTab} onValueChange={setActiveTab} className="flex-1 flex flex-col">
        <TabsList className="w-full justify-start rounded-none border-b border-slate-800 bg-slate-900/50 p-0 h-10">
          <TabsTrigger value="chat" className="rounded-none data-[state=active]:bg-slate-800">
            <MessageSquare className="w-4 h-4 mr-2" />
            {isZh ? '对话' : 'Chat'}
          </TabsTrigger>
          <TabsTrigger value="completions" className="rounded-none data-[state=active]:bg-slate-800">
            <Wand2 className="w-4 h-4 mr-2" />
            {isZh ? '补全' : 'Completions'}
            {completions.length > 0 && (
              <Badge variant="secondary" className="ml-2 text-xs">
                {completions.length}
              </Badge>
            )}
          </TabsTrigger>
          <TabsTrigger value="reviews" className="rounded-none data-[state=active]:bg-slate-800">
            <Bug className="w-4 h-4 mr-2" />
            {isZh ? '审查' : 'Reviews'}
            {reviews.length > 0 && (
              <Badge variant="secondary" className="ml-2 text-xs">
                {reviews.length}
              </Badge>
            )}
          </TabsTrigger>
        </TabsList>

        {/* Chat Tab */}
        <TabsContent value="chat" className="flex-1 flex flex-col m-0 p-0">
          <ScrollArea className="flex-1 p-4">
            <div className="space-y-4">
              {messages.length === 0 && !isStreaming && (
                <div className="text-center py-8 text-slate-500">
                  <Bot className="w-12 h-12 mx-auto mb-4 opacity-50" />
                  <p>{isZh ? '开始与 AI 助手对话' : 'Start chatting with AI Assistant'}</p>
                  <p className="text-sm mt-1 opacity-70">
                    {isZh ? '我可以帮助你编写代码、调试问题、解释概念等' : 'I can help you write code, debug issues, explain concepts, etc.'}
                  </p>
                </div>
              )}

              {messages.map((message, index) => (
                <div
                  key={message.id || index}
                  className={`flex gap-3 ${message.role === 'user' ? 'flex-row-reverse' : ''}`}
                >
                  <div
                    className={`w-8 h-8 rounded-full flex items-center justify-center flex-shrink-0 ${
                      message.role === 'user'
                        ? 'bg-blue-500/20'
                        : 'bg-purple-500/20'
                    }`}
                  >
                    {message.role === 'user' ? (
                      <Code2 className="w-4 h-4 text-blue-400" />
                    ) : (
                      <Bot className="w-4 h-4 text-purple-400" />
                    )}
                  </div>
                  <div
                    className={`max-w-[80%] p-3 rounded-lg ${
                      message.role === 'user'
                        ? 'bg-blue-500/20 text-blue-100'
                        : 'bg-slate-800 text-slate-200'
                    }`}
                  >
                    <p className="text-sm whitespace-pre-wrap">{message.content}</p>
                    <span className="text-xs text-slate-500 mt-1 block">
                      {formatTime(message.timestamp)}
                    </span>
                  </div>
                </div>
              ))}

              {/* 流式消息显示 */}
              {isStreaming && currentStreamingMessage && (
                <div className="flex gap-3">
                  <div className="w-8 h-8 rounded-full bg-purple-500/20 flex items-center justify-center">
                    <Bot className="w-4 h-4 text-purple-400" />
                  </div>
                  <div className="max-w-[80%] p-3 rounded-lg bg-slate-800 text-slate-200">
                    <p className="text-sm whitespace-pre-wrap">{currentStreamingMessage}</p>
                    <span className="text-xs text-slate-500 mt-1 block flex items-center gap-1">
                      <Loader2 className="w-3 h-3 animate-spin" />
                      {isZh ? '生成中...' : 'Generating...'}
                    </span>
                  </div>
                </div>
              )}

              <div ref={messagesEndRef} />
            </div>
          </ScrollArea>

          <div className="p-3 border-t border-slate-800">
            <div className="flex gap-2">
              <Input
                placeholder={isZh ? '输入消息...' : 'Type a message...'}
                value={chatInput}
                onChange={(e) => setChatInput(e.target.value)}
                onKeyDown={(e) => {
                  if (e.key === 'Enter' && !e.shiftKey) {
                    e.preventDefault();
                    handleSendMessage();
                  }
                }}
                className="bg-slate-800 border-slate-700"
                disabled={!isConnected || isLoading}
              />
              {isStreaming ? (
                <Button
                  size="icon"
                  variant="destructive"
                  onClick={() => cancelStream()}
                >
                  <X className="w-4 h-4" />
                </Button>
              ) : (
                <Button
                  size="icon"
                  onClick={handleSendMessage}
                  disabled={!isConnected || isLoading || !chatInput.trim()}
                >
                  {isLoading ? (
                    <Loader2 className="w-4 h-4 animate-spin" />
                  ) : (
                    <Send className="w-4 h-4" />
                  )}
                </Button>
              )}
            </div>
            <div className="flex items-center justify-between mt-2">
              <p className="text-xs text-slate-500">
                {isZh ? 'Shift+Enter 换行' : 'Shift+Enter for new line'}
              </p>
              {messages.length > 0 && (
                <Button
                  variant="ghost"
                  size="sm"
                  className="h-6 text-xs"
                  onClick={() => clearMessages()}
                >
                  {isZh ? '清空对话' : 'Clear chat'}
                </Button>
              )}
            </div>
          </div>
        </TabsContent>

        {/* Completions Tab */}
        <TabsContent value="completions" className="flex-1 m-0 p-0">
          <div className="flex items-center justify-between p-3 border-b border-slate-800">
            <span className="text-sm text-slate-400">
              {isZh ? 'AI 代码补全建议' : 'AI-powered code suggestions'}
            </span>
            <Button variant="ghost" size="sm" onClick={clearCompletions}>
              <X className="w-4 h-4 mr-1" />
              {isZh ? '清空' : 'Clear'}
            </Button>
          </div>
          <ScrollArea className="h-[calc(100%-50px)]">
            <div className="p-3 space-y-3">
              {completions.length === 0 ? (
                <div className="text-center py-8 text-slate-500">
                  <Wand2 className="w-12 h-12 mx-auto mb-4 opacity-50" />
                  <p>{isZh ? '暂无补全建议' : 'No completions available'}</p>
                  <p className="text-sm mt-1">
                    {isZh ? '开始编写代码以获取 AI 建议' : 'Start typing to get AI suggestions'}
                  </p>
                </div>
              ) : (
                completions.map((completion, index) => (
                  <div
                    key={index}
                    className="p-3 rounded-lg bg-slate-800/50 border border-slate-700"
                  >
                    <div className="flex items-center justify-between mb-2">
                      <div className="flex items-center gap-2">
                        <Wand2 className="w-4 h-4 text-purple-400" />
                        <span className="text-sm font-medium text-slate-200">
                          {isZh ? '补全建议' : 'Suggestion'}
                        </span>
                      </div>
                      <Badge variant="outline" className="text-xs">
                        {Math.round(completion.confidence * 100)}% {isZh ? '置信度' : 'confidence'}
                      </Badge>
                    </div>
                    <pre className="text-sm text-slate-300 bg-slate-900 p-2 rounded overflow-x-auto">
                      {completion.text}
                    </pre>
                  </div>
                ))
              )}
            </div>
          </ScrollArea>
        </TabsContent>

        {/* Reviews Tab */}
        <TabsContent value="reviews" className="flex-1 m-0 p-0">
          <div className="flex items-center justify-between p-3 border-b border-slate-800">
            <span className="text-sm text-slate-400">
              {isZh ? '代码审查结果' : 'Code review findings'}
            </span>
            <Button variant="ghost" size="sm" onClick={clearReviews}>
              <X className="w-4 h-4 mr-1" />
              {isZh ? '清空' : 'Clear'}
            </Button>
          </div>
          <ScrollArea className="h-[calc(100%-50px)]">
            <div className="p-3 space-y-3">
              {reviews.length === 0 ? (
                <div className="text-center py-8 text-slate-500">
                  <CheckCircle className="w-12 h-12 mx-auto mb-4 opacity-50" />
                  <p>{isZh ? '未发现代码问题' : 'No issues found'}</p>
                  <p className="text-sm mt-1">
                    {isZh ? '你的代码看起来不错！' : 'Your code looks great!'}
                  </p>
                </div>
              ) : (
                reviews.map((review, index) => (
                  <div
                    key={index}
                    className="p-3 rounded-lg bg-slate-800/50 border border-slate-700"
                  >
                    <button
                      className="w-full flex items-start gap-2"
                      onClick={() => toggleReview(index)}
                    >
                      {getSeverityIcon(review.severity)}
                      <div className="flex-1 text-left">
                        <div className="flex items-center gap-2 flex-wrap">
                          <span className="text-sm font-medium text-slate-200">
                            {review.file}:{review.line}
                          </span>
                          {getSeverityBadge(review.severity)}
                          {getCategoryBadge(review.category)}
                        </div>
                        <p className="text-sm text-slate-400 mt-1">
                          {review.message}
                        </p>
                      </div>
                      {expandedReviews.has(index) ? (
                        <ChevronDown className="w-4 h-4" />
                      ) : (
                        <ChevronRight className="w-4 h-4" />
                      )}
                    </button>
                    {expandedReviews.has(index) && review.suggestion && (
                      <div className="mt-3 pl-6">
                        <p className="text-xs text-slate-500 mb-1">
                          {isZh ? '建议：' : 'Suggestion:'}
                        </p>
                        <pre className="text-sm text-green-400 bg-slate-900 p-2 rounded">
                          {review.suggestion}
                        </pre>
                      </div>
                    )}
                  </div>
                ))
              )}
            </div>
          </ScrollArea>
        </TabsContent>
      </Tabs>
    </div>
  );
}

export default AICodeAssistant;
