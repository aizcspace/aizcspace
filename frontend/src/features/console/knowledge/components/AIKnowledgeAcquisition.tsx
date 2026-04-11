import { useState } from 'react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { useLanguage } from '@/context/LanguageContext';
import { apiClient } from '@/services/api';
import { toast } from 'sonner';
import { Sparkles, Send, Loader2, Brain, Zap, MessageSquare } from 'lucide-react';
import ProjectDropdown from './ProjectDropdown';
import { motion } from 'framer-motion';

// Animation component
const FadeIn = ({ children, delay = 0 }: { children: React.ReactNode; delay?: number }) => (
  <motion.div
    initial={{ opacity: 0, y: 20 }}
    animate={{ opacity: 1, y: 0 }}
    transition={{ duration: 0.5, delay, ease: [0.25, 0.4, 0.25, 1] }}
  >
    {children}
  </motion.div>
);

// GlassCard component with glassmorphism
const GlassCard = ({ children, className = '', hover = true }: { children: React.ReactNode; className?: string; hover?: boolean }) => (
  <div className={`relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl ${hover ? 'group hover:border-white/20 transition-all duration-500' : ''} ${className}`}>
    {/* Glow effect */}
    <div className="absolute inset-0 bg-gradient-to-br from-amber-500/5 via-orange-500/5 to-rose-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

interface Message {
  role: 'user' | 'assistant';
  content: string;
}

export default function AIKnowledgeAcquisition({ projectId, onProjectChange }: { projectId: string; onProjectChange: (id: string) => void }) {
  const [messages, setMessages] = useState<Message[]>([]);
  const [input, setInput] = useState('');
  const [loading, setLoading] = useState(false);
  const { isZh } = useLanguage();

  const sendMessage = async () => {
    if (!input.trim() || loading) return;
    if (!projectId) {
      toast.error(isZh ? '请先选择项目' : 'Please select a project');
      return;
    }

    const userMessage = input.trim();
    setInput('');
    setMessages(prev => [...prev, { role: 'user', content: userMessage }]);
    setLoading(true);

    try {
      const response = await apiClient.post('/v1/knowledge/ai-acquire', {
        query: userMessage,
        projectId
      });

      setMessages(prev => [...prev, {
        role: 'assistant',
        content: response.data?.message || 'Processing...'
      }]);

      if (response.data?.status === 'completed') {
        toast.success(isZh ? '知识已获取并上传到R2R' : 'Knowledge acquired and uploaded to R2R');
      }
    } catch (error: any) {
      toast.error(error.response?.data?.detail || (isZh ? 'AI处理失败' : 'AI processing failed'));
      setMessages(prev => [...prev, {
        role: 'assistant',
        content: isZh ? '抱歉，处理失败了' : 'Sorry, processing failed'
      }]);
    } finally {
      setLoading(false);
    }
  };

  const examples = [
    isZh ? '帮我搜索React Hooks的最佳实践' : 'Search for React Hooks best practices',
    isZh ? '获取Python异步编程的相关知识' : 'Get knowledge about Python async programming',
    isZh ? '整理微服务架构的设计模式' : 'Organize microservices architecture design patterns',
  ];

  return (
    <div className="h-full flex flex-col">
      {/* Header */}
      <FadeIn>
        <div className="p-4 border-b border-white/10 bg-gradient-to-r from-amber-500/5 via-orange-500/5 to-rose-500/5 rounded-t-2xl">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-3">
              <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-amber-500 via-orange-500 to-rose-500 flex items-center justify-center shadow-lg">
                <Sparkles className="w-5 h-5 text-white" />
              </div>
              <div>
                <h3 className="font-semibold text-white">{isZh ? 'AI 知识获取' : 'AI Knowledge Acquisition'}</h3>
                <p className="text-sm text-gray-400">
                  {isZh ? '告诉AI你需要什么知识，它会自动搜索、整理并生成MD文档' : 'Tell AI what knowledge you need, it will search, organize and generate MD documents'}
                </p>
              </div>
            </div>
            <ProjectDropdown value={projectId} onChange={onProjectChange} />
          </div>
        </div>
      </FadeIn>

      {/* Chat Area */}
      <div className="flex-1 overflow-y-auto p-4 space-y-4 min-h-[400px]">
        {messages.length === 0 && (
          <FadeIn>
            <div className="text-center text-gray-400 mt-8">
              <div className="w-20 h-20 mx-auto mb-6 rounded-full bg-gradient-to-br from-amber-500/20 via-orange-500/20 to-rose-500/20 flex items-center justify-center">
                <Brain className="w-10 h-10 text-amber-400" />
              </div>
              <h4 className="text-lg font-semibold text-white mb-2">
                {isZh ? '开始AI知识对话' : 'Start AI Knowledge Chat'}
              </h4>
              <p className="text-gray-500 mb-6">
                {isZh ? '让AI帮你搜索、整理和生成知识文档' : 'Let AI help you search, organize and generate knowledge documents'}
              </p>
              <div className="space-y-2">
                <p className="text-sm text-gray-500 mb-3">{isZh ? '试试这些示例：' : 'Try these examples:'}</p>
                <div className="flex flex-wrap gap-2 justify-center">
                  {examples.map((example, i) => (
                    <button
                      key={i}
                      onClick={() => setInput(example)}
                      className="px-4 py-2 rounded-lg bg-white/5 border border-white/10 text-blue-400 hover:bg-white/10 hover:border-blue-500/30 transition-all text-sm"
                    >
                      "{example}"
                    </button>
                  ))}
                </div>
              </div>
            </div>
          </FadeIn>
        )}

        {messages.map((msg, i) => (
          <motion.div
            key={i}
            initial={{ opacity: 0, y: 10 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.3 }}
            className={`flex ${msg.role === 'user' ? 'justify-end' : 'justify-start'}`}
          >
            <div className={`max-w-[80%] rounded-2xl p-4 ${
              msg.role === 'user'
                ? 'bg-gradient-to-br from-blue-500 to-purple-500 text-white shadow-lg'
                : 'bg-slate-800/50 border border-white/10 text-gray-100'
            }`}>
              <div className="flex items-center gap-2 mb-2">
                {msg.role === 'user' ? (
                  <MessageSquare className="w-4 h-4" />
                ) : (
                  <Zap className="w-4 h-4 text-amber-400" />
                )}
                <span className="text-xs font-medium opacity-80">
                  {msg.role === 'user' ? (isZh ? '你' : 'You') : (isZh ? 'AI助手' : 'AI Assistant')}
                </span>
              </div>
              <p className="whitespace-pre-wrap">{msg.content}</p>
            </div>
          </motion.div>
        ))}

        {loading && (
          <motion.div
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            className="flex justify-start"
          >
            <div className="bg-slate-800/50 border border-white/10 rounded-2xl p-4 flex items-center gap-3">
              <div className="w-8 h-8 rounded-lg bg-gradient-to-br from-amber-500 to-orange-500 flex items-center justify-center">
                <Loader2 className="w-4 h-4 text-white animate-spin" />
              </div>
              <span className="text-gray-400">{isZh ? 'AI正在思考中...' : 'AI is thinking...'}</span>
            </div>
          </motion.div>
        )}
      </div>

      {/* Input Area */}
      <FadeIn delay={0.2}>
        <div className="p-4 border-t border-white/10 bg-white/5">
          <div className="flex gap-3">
            <Input
              placeholder={isZh ? '描述你需要的知识...' : 'Describe the knowledge you need...'}
              value={input}
              onChange={(e) => setInput(e.target.value)}
              onKeyPress={(e) => e.key === 'Enter' && !e.shiftKey && sendMessage()}
              disabled={loading}
              className="flex-1 rounded-xl border-white/10 bg-slate-900/50 text-white placeholder:text-gray-500 focus:border-blue-500/50 h-12"
            />
            <Button
              onClick={sendMessage}
              disabled={loading || !input.trim()}
              className="rounded-xl bg-gradient-to-r from-amber-500 via-orange-500 to-rose-500 hover:from-amber-600 hover:via-orange-600 hover:to-rose-600 text-white h-12 px-6 shadow-lg shadow-orange-500/25 disabled:opacity-50"
            >
              {loading ? (
                <Loader2 className="w-5 h-5 animate-spin" />
              ) : (
                <Send className="w-5 h-5" />
              )}
            </Button>
          </div>
        </div>
      </FadeIn>
    </div>
  );
}
