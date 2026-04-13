import { useEffect, useState } from 'react';
import { useLanguage } from '@/context/LanguageContext';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import { FileText, Download, Trash2, Search, MessageSquare, Send, ArrowLeft, Brain, Sparkles } from 'lucide-react';
import { apiClient } from '@/services/api';
import { toast } from 'sonner';
import { motion } from 'framer-motion';

interface Document {
  id: string;
  title: string;
  content?: string;
  metadata?: any;
  created_at: string;
  size?: number;
}

interface Message {
  role: 'user' | 'assistant';
  content: string;
}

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
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

export default function CollectionDetailView({
  collectionId,
  collectionName,
  projectId,
  onBack
}: {
  collectionId: string;
  collectionName: string;
  projectId?: string;
  onBack: () => void;
}) {
  const { isZh } = useLanguage();
  const [documents, setDocuments] = useState<Document[]>([]);
  const [loading, setLoading] = useState(false);
  const [search, setSearch] = useState('');
  const [selectedDoc, setSelectedDoc] = useState<Document | null>(null);
  const [showChat, setShowChat] = useState(false);
  const [messages, setMessages] = useState<Message[]>([]);
  const [input, setInput] = useState('');
  const [sending, setSending] = useState(false);

  useEffect(() => {
    loadDocuments();
  }, [collectionId]);

  const loadDocuments = async () => {
    setLoading(true);
    try {
      const params: any = { collection_id: collectionId };
      if (projectId) params.projectId = projectId;

      const response = await apiClient.get('/v1/documents', params);
      setDocuments(response.data?.results || []);
    } catch (error) {
      toast.error(isZh ? '加载文档失败' : 'Failed to load documents');
    } finally {
      setLoading(false);
    }
  };

  const viewDocument = async (doc: Document) => {
    try {
      const params: any = { document_id: doc.id };
      if (projectId) params.projectId = projectId;

      const response = await apiClient.get('/v1/documents/content', params);
      setSelectedDoc({ ...doc, content: response.data?.content || '' });
    } catch (error) {
      toast.error(isZh ? '加载文档内容失败' : 'Failed to load document content');
    }
  };

  const deleteDocument = async (docId: string) => {
    if (!confirm(isZh ? '确定删除此文档？' : 'Delete this document?')) return;

    try {
      const query = projectId ? { projectId } : undefined;
      await apiClient.request({ method: 'DELETE', url: `/v1/documents/${docId}`, params: query });
      toast.success(isZh ? '删除成功' : 'Deleted successfully');
      loadDocuments();
    } catch (error) {
      toast.error(isZh ? '删除失败' : 'Failed to delete');
    }
  };

  const sendMessage = async () => {
    if (!input.trim() || sending) return;

    const userMessage = input.trim();
    setInput('');
    setMessages(prev => [...prev, { role: 'user', content: userMessage }]);
    setSending(true);

    try {
      const response = await apiClient.post('/v1/chat', {
        collection_id: collectionId,
        message: userMessage,
        projectId
      });

      setMessages(prev => [...prev, {
        role: 'assistant',
        content: response.data?.answer || 'No response'
      }]);
    } catch (error) {
      toast.error(isZh ? 'AI 回复失败' : 'AI response failed');
    } finally {
      setSending(false);
    }
  };

  const filteredDocs = documents.filter(doc =>
    !search || doc.title?.toLowerCase().includes(search.toLowerCase())
  );

  return (
    <div className="space-y-6">
      {/* Header */}
      <FadeIn>
        <GlassCard className="p-6">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-4">
              <Button
                variant="ghost"
                onClick={onBack}
                className="text-gray-400 hover:text-white hover:bg-white/10"
              >
                <ArrowLeft className="w-4 h-4 mr-2" />
                {isZh ? '返回' : 'Back'}
              </Button>
              <div className="h-6 w-px bg-white/10" />
              <div>
                <div className="flex items-center gap-3">
                  <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-blue-500 via-purple-500 to-pink-500 flex items-center justify-center shadow-lg">
                    <FileText className="w-5 h-5 text-white" />
                  </div>
                  <div>
                    <h2 className="text-2xl font-bold text-white">{collectionName}</h2>
                    <p className="text-sm text-gray-400">
                      <Badge variant="outline" className="bg-blue-500/10 text-blue-400 border-blue-500/20">
                        {documents.length} {isZh ? '个文档' : 'documents'}
                      </Badge>
                    </p>
                  </div>
                </div>
              </div>
            </div>
            <Button
              onClick={() => setShowChat(true)}
              className="rounded-xl bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 hover:from-blue-600 hover:via-purple-600 hover:to-pink-600 text-white shadow-lg shadow-purple-500/25"
            >
              <Brain className="w-4 h-4 mr-2" />
              {isZh ? 'AI 对话' : 'AI Chat'}
            </Button>
          </div>
        </GlassCard>
      </FadeIn>

      {/* Search Bar */}
      <FadeIn delay={0.1}>
        <GlassCard className="p-4">
          <div className="flex gap-3">
            <div className="relative flex-1">
              <Search className="absolute left-3 top-1/2 transform -translate-y-1/2 text-gray-500 w-4 h-4" />
              <Input
                placeholder={isZh ? '搜索文档...' : 'Search documents...'}
                value={search}
                onChange={(e) => setSearch(e.target.value)}
                className="w-full pl-10 rounded-xl border-white/10 bg-white/5 text-white placeholder:text-gray-500 focus:border-blue-500/50"
              />
            </div>
            <Button
              variant="outline"
              onClick={loadDocuments}
              className="rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300 hover:text-white"
            >
              <Sparkles className="w-4 h-4 mr-2" />
              {isZh ? '刷新' : 'Refresh'}
            </Button>
          </div>
        </GlassCard>
      </FadeIn>

      {/* Documents Grid */}
      <FadeIn delay={0.2}>
        <GlassCard className="p-6" hover={false}>
          {loading ? (
            <div className="flex items-center justify-center py-16">
              <div className="text-center">
                <div className="w-16 h-16 mx-auto mb-4 rounded-full bg-gradient-to-br from-blue-500/20 to-purple-500/20 flex items-center justify-center animate-pulse">
                  <FileText className="w-8 h-8 text-blue-400" />
                </div>
                <p className="text-gray-400">{isZh ? '加载中...' : 'Loading...'}</p>
              </div>
            </div>
          ) : filteredDocs.length === 0 ? (
            <div className="text-center py-16">
              <div className="w-20 h-20 mx-auto mb-6 rounded-full bg-gradient-to-br from-blue-500/20 to-purple-500/20 flex items-center justify-center">
                <FileText className="w-10 h-10 text-blue-400" />
              </div>
              <h3 className="text-xl font-bold text-white mb-2">
                {isZh ? '暂无文档' : 'No Documents'}
              </h3>
              <p className="text-gray-400">
                {isZh ? '该知识库中还没有文档' : 'No documents in this knowledge base yet'}
              </p>
            </div>
          ) : (
            <div className="grid gap-4">
              {filteredDocs.map((doc, index) => (
                <motion.div
                  key={doc.id}
                  initial={{ opacity: 0, y: 10 }}
                  animate={{ opacity: 1, y: 0 }}
                  transition={{ duration: 0.3, delay: index * 0.05 }}
                >
                  <div className="group p-4 rounded-xl bg-white/5 border border-white/10 hover:border-white/20 hover:bg-white/10 transition-all">
                    <div className="flex items-start justify-between gap-4">
                      <div className="flex-1 min-w-0">
                        <div className="flex items-center gap-3 mb-2">
                          <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-blue-500/20 to-purple-500/20 flex items-center justify-center">
                            <FileText className="w-5 h-5 text-blue-400" />
                          </div>
                          <div>
                            <h3 className="font-semibold text-white group-hover:text-blue-400 transition-colors truncate">
                              {doc.title}
                            </h3>
                            <div className="text-xs text-gray-500 flex items-center gap-2">
                              <span>{new Date(doc.created_at).toLocaleString()}</span>
                              {doc.size && (
                                <>
                                  <span className="w-1 h-1 rounded-full bg-gray-500" />
                                  <span>{(doc.size / 1024).toFixed(1)} KB</span>
                                </>
                              )}
                            </div>
                          </div>
                        </div>
                      </div>
                      <div className="flex gap-2">
                        <Button
                          size="sm"
                          variant="outline"
                          onClick={() => viewDocument(doc)}
                          className="rounded-lg border-white/10 bg-white/5 hover:bg-white/10 text-gray-300 hover:text-white"
                        >
                          {isZh ? '查看' : 'View'}
                        </Button>
                        <Button
                          size="sm"
                          variant="outline"
                          onClick={() => deleteDocument(doc.id)}
                          className="rounded-lg border-rose-500/20 bg-rose-500/5 hover:bg-rose-500/10 text-rose-400 hover:text-rose-300"
                        >
                          <Trash2 className="w-4 h-4" />
                        </Button>
                      </div>
                    </div>
                  </div>
                </motion.div>
              ))}
            </div>
          )}
        </GlassCard>
      </FadeIn>

      {/* Document Content Dialog */}
      <Dialog open={!!selectedDoc} onOpenChange={() => setSelectedDoc(null)}>
        <DialogContent className="max-w-4xl max-h-[80vh] overflow-hidden bg-slate-900 border-white/10">
          <DialogHeader>
            <DialogTitle className="text-white flex items-center gap-3">
              <div className="w-8 h-8 rounded-lg bg-gradient-to-br from-blue-500 to-purple-500 flex items-center justify-center">
                <FileText className="w-4 h-4 text-white" />
              </div>
              {selectedDoc?.title}
            </DialogTitle>
          </DialogHeader>
          <div className="overflow-y-auto max-h-[60vh] mt-4">
            <div className="p-4 rounded-xl bg-slate-800/50 border border-white/10">
              <pre className="whitespace-pre-wrap text-sm text-gray-300 font-mono">
                {selectedDoc?.content || (isZh ? '无内容' : 'No content')}
              </pre>
            </div>
          </div>
        </DialogContent>
      </Dialog>

      {/* AI Chat Dialog */}
      <Dialog open={showChat} onOpenChange={setShowChat}>
        <DialogContent className="max-w-2xl h-[600px] flex flex-col bg-slate-900 border-white/10">
          <DialogHeader>
            <DialogTitle className="text-white flex items-center gap-3">
              <div className="w-8 h-8 rounded-lg bg-gradient-to-br from-blue-500 via-purple-500 to-pink-500 flex items-center justify-center">
                <Brain className="w-4 h-4 text-white" />
              </div>
              {isZh ? 'AI 知识库对话' : 'AI Knowledge Chat'}
            </DialogTitle>
          </DialogHeader>
          <div className="flex-1 overflow-y-auto space-y-3 p-4 rounded-xl bg-slate-800/30 border border-white/10 mt-4">
            {messages.length === 0 && (
              <div className="text-center text-gray-400 py-8">
                <Brain className="w-12 h-12 mx-auto mb-4 text-blue-400" />
                <p>{isZh ? '开始与AI助手对话' : 'Start chatting with AI assistant'}</p>
              </div>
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
                    : 'bg-slate-800/80 border border-white/10 text-gray-100'
                }`}>
                  <div className="flex items-center gap-2 mb-2">
                    {msg.role === 'user' ? (
                      <MessageSquare className="w-4 h-4" />
                    ) : (
                      <Brain className="w-4 h-4 text-blue-400" />
                    )}
                    <span className="text-xs font-medium opacity-80">
                      {msg.role === 'user' ? (isZh ? '你' : 'You') : (isZh ? 'AI助手' : 'AI Assistant')}
                    </span>
                  </div>
                  <p className="whitespace-pre-wrap">{msg.content}</p>
                </div>
              </motion.div>
            ))}
          </div>
          <div className="flex gap-2 pt-4 border-t border-white/10">
            <Input
              placeholder={isZh ? '输入问题...' : 'Ask a question...'}
              value={input}
              onChange={(e) => setInput(e.target.value)}
              onKeyPress={(e) => e.key === 'Enter' && sendMessage()}
              disabled={sending}
              className="flex-1 rounded-xl border-white/10 bg-white/5 text-white placeholder:text-gray-500 focus:border-blue-500/50"
            />
            <Button
              onClick={sendMessage}
              disabled={sending}
              className="rounded-xl bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 hover:from-blue-600 hover:via-purple-600 hover:to-pink-600 text-white"
            >
              <Send className="w-4 h-4" />
            </Button>
          </div>
        </DialogContent>
      </Dialog>
    </div>
  );
}
