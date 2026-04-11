import { useEffect, useState } from 'react';
import { useLanguage } from '@/context/LanguageContext';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { deleteNamespace, listNamespaces, type Namespace } from '@/services/knowledge';
import { toast } from 'sonner';
import { BookOpen, FileText, Database, Network, Eye, EyeOff, Calendar, RefreshCw, CheckCircle, Clock, AlertCircle, Activity, Upload, Trash2, Sparkles } from 'lucide-react';
import UploadDialog from '../components/UploadDialog';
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
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

// Status badge component
const StatusBadge = ({ status, color }: { status: string; color: string }) => (
  <span className={`inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium ${color}`}>
    <span className="w-1.5 h-1.5 rounded-full bg-current mr-1.5 animate-pulse" />
    {status}
  </span>
);

type KnowledgeBaseRow = {
  id: string;
  name: string;
  tags: string[];
  visibility: 'private'|'public';
  vectorDim: number;
  docCount: number;
  indexStatus: string;
  updatedAt: string;
  projectId?: string;
  projectName?: string;
};

export default function KnowledgeList({ search, projectId }: { search: string; projectId: string }) {
  const [rows, setRows] = useState<KnowledgeBaseRow[]>([]);
  const [loading, setLoading] = useState(false);
  const [uploadDialog, setUploadDialog] = useState<{ open: boolean; collection: KnowledgeBaseRow | null }>({ open: false, collection: null });
  const { isZh } = useLanguage();

  useEffect(()=>{
    setLoading(true);
    // Pass projectId, if empty then show all projects
    listNamespaces({ project_id: projectId || undefined })
      .then((res) => {
        const list: Namespace[] = res?.namespaces || [];
        const mapped: KnowledgeBaseRow[] = list
          .filter((n) => {
            if (!search) return true;
            const searchLower = search.toLowerCase();
            return String(n.name || '').toLowerCase().includes(searchLower) ||
                   String(n.projectName || '').toLowerCase().includes(searchLower);
          })
          .map((n) => ({
            id: n.name,
            name: n.name,
            tags: [],
            visibility: 'private',
            vectorDim: 0,
            docCount: n.documentCount || 0,
            indexStatus: 'ready',
            updatedAt: new Date().toISOString(),
            projectId: n.projectId,
            projectName: n.projectName,
          }));
        setRows(mapped);
      })
      .catch((error: any) => {
        const errorMsg = error?.message || (isZh ? '加载知识库列表失败' : 'Failed to load knowledge bases');
        console.error('[KnowledgeList] Failed to fetch namespaces:', { error, projectId, search });
        toast.error(errorMsg);
        setRows([]);
      })
      .finally(()=>setLoading(false));
  }, [search, projectId, isZh]);

  const getStatusInfo = (status: string) => {
    switch (status) {
      case 'ready':
        return {
          color: 'text-emerald-400 bg-emerald-500/10 border-emerald-500/20',
          icon: CheckCircle,
          text: isZh ? '就绪' : 'Ready'
        };
      case 'indexing':
        return {
          color: 'text-amber-400 bg-amber-500/10 border-amber-500/20',
          icon: Clock,
          text: isZh ? '索引中' : 'Indexing'
        };
      case 'failed':
        return {
          color: 'text-rose-400 bg-rose-500/10 border-rose-500/20',
          icon: AlertCircle,
          text: isZh ? '失败' : 'Failed'
        };
      default:
        return {
          color: 'text-gray-400 bg-gray-500/10 border-gray-500/20',
          icon: Activity,
          text: status
        };
    }
  };

  const onReindex = async (kbId: string) => {
    try {
      // R2R /v2/knowledge does not expose a unified reindex endpoint yet
      void kbId;
      void projectId;
      toast.info(isZh ? '后端未提供"重建索引"接口（需要在网关补：/v2/knowledge/namespaces/:name/reindex）' : 'Reindex endpoint not available yet (recommend: /v2/knowledge/namespaces/:name/reindex)');
    } catch (e) {
      toast.error(isZh ? '触发失败' : 'Failed to trigger');
    }
  };

  const onDelete = async (name: string) => {
    const ok = window.confirm(isZh ? `确认删除 namespace：${name} ？这会删除该 namespace 下的文档。` : `Delete namespace ${name}? This will delete its documents.`);
    if (!ok) return;
    try {
      await deleteNamespace(name, { project_id: projectId });
      toast.success(isZh ? '已删除' : 'Deleted');
      // reload
      setLoading(true);
      const res = await listNamespaces({ project_id: projectId });
      const list: Namespace[] = res?.namespaces || [];
      const mapped: KnowledgeBaseRow[] = list
        .filter((n) => {
          if (!search) return true;
          return String(n.name || '').toLowerCase().includes(String(search).toLowerCase());
        })
        .map((n) => ({
          id: n.name,
          name: n.name,
          tags: [],
          visibility: 'private',
          vectorDim: 0,
          docCount: n.documentCount || 0,
          indexStatus: 'ready',
          updatedAt: new Date().toISOString(),
        }));
      setRows(mapped);
    } catch (e: any) {
      toast.error((isZh ? '删除失败：' : 'Delete failed: ') + (e?.message || 'unknown'));
    } finally {
      setLoading(false);
    }
  };

  if (loading) {
    return (
      <div className="flex items-center justify-center py-16">
        <div className="text-center">
          <div className="w-16 h-16 mx-auto mb-4 rounded-full bg-gradient-to-br from-blue-500/20 to-purple-500/20 flex items-center justify-center animate-pulse">
            <BookOpen className="w-8 h-8 text-blue-400" />
          </div>
          <p className="text-gray-400">{isZh ? '加载中...' : 'Loading...'}</p>
        </div>
      </div>
    );
  }

  if (rows.length === 0) {
    return (
      <FadeIn>
        <div className="flex items-center justify-center py-16">
          <GlassCard className="p-8 text-center max-w-md">
            <div className="w-20 h-20 mx-auto mb-6 rounded-full bg-gradient-to-br from-blue-500/20 to-purple-500/20 flex items-center justify-center">
              <BookOpen className="w-10 h-10 text-blue-400" />
            </div>
            <h3 className="text-xl font-bold text-white mb-2">
              {isZh ? '暂无知识库' : 'No Knowledge Bases'}
            </h3>
            <p className="text-gray-400 mb-6">
              {isZh ? '开始创建您的第一个知识库' : 'Start by creating your first knowledge base'}
            </p>
            <Button
              className="rounded-xl bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 text-white"
            >
              <Sparkles className="w-4 h-4 mr-2" />
              {isZh ? '创建知识库' : 'Create Knowledge Base'}
            </Button>
          </GlassCard>
        </div>
      </FadeIn>
    );
  }

  return (
    <div className="w-full">
      {/* Stats Info */}
      <div className="flex items-center gap-4 mb-6">
        <div className="flex items-center gap-2 text-sm text-gray-400">
          <CheckCircle className="w-5 h-5 text-emerald-400" />
          <span className="font-medium">
            {isZh ? '共找到' : 'Found'}
          </span>
          <span className="px-2 py-1 bg-blue-500/10 text-blue-400 rounded-full text-sm font-medium border border-blue-500/20">
            {rows.length}
          </span>
          <span>
            {isZh ? '个知识库' : 'knowledge bases'}
          </span>
        </div>
      </div>

      {/* Table Header */}
      <div className="bg-white/5 rounded-xl p-4 mb-4 border border-white/10">
        <div className="grid grid-cols-12 gap-4 text-sm font-medium text-gray-400">
          <div className="col-span-4 flex items-center gap-2">
            <BookOpen className="w-4 h-4" />
            {isZh ? '名称/标签' : 'Name/Tags'}
          </div>
          <div className="col-span-1 flex items-center gap-2">
            <FileText className="w-4 h-4" />
            {isZh ? '文档数' : 'Docs'}
          </div>
          <div className="col-span-2 flex items-center gap-2">
            <Database className="w-4 h-4" />
            {isZh ? '索引状态' : 'Index Status'}
          </div>
          <div className="col-span-2 flex items-center gap-2">
            <Network className="w-4 h-4" />
            {isZh ? '向量维度' : 'Vector Dim'}
          </div>
          <div className="col-span-1 flex items-center gap-2">
            <Eye className="w-4 h-4" />
            {isZh ? '可见性' : 'Visibility'}
          </div>
          <div className="col-span-2 flex items-center gap-2">
            <Calendar className="w-4 h-4" />
            {isZh ? '更新时间' : 'Updated'}
          </div>
        </div>
      </div>

      {/* Knowledge Base List */}
      <div className="space-y-3">
        {rows.map((r, index) => {
          const statusInfo = getStatusInfo(r.indexStatus);
          const StatusIcon = statusInfo.icon;

          return (
            <motion.div
              key={r.id}
              initial={{ opacity: 0, x: -20 }}
              animate={{ opacity: 1, x: 0 }}
              transition={{ duration: 0.3, delay: 0.05 * index }}
            >
              <GlassCard className="p-5 hover:border-white/20 transition-all duration-300">
                <div className="grid grid-cols-12 gap-4 items-center">
                  {/* Name and Tags */}
                  <div className="col-span-4">
                    <div className="flex items-center gap-3">
                      <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-blue-500 to-purple-500 text-white flex items-center justify-center shadow-lg">
                        <BookOpen className="w-5 h-5" />
                      </div>
                      <div className="flex-1 min-w-0">
                        <h3 className="font-semibold text-white truncate group-hover:text-blue-400 transition-colors">{r.name}</h3>
                        <div className="flex items-center gap-2 mt-1">
                          {r.projectName && (
                            <Badge variant="outline" className="text-xs px-2 py-1 bg-blue-500/10 text-blue-400 border-blue-500/20">
                              📁 {r.projectName}
                            </Badge>
                          )}
                          {r.tags.slice(0, 2).map(t => (
                            <Badge key={t} variant="secondary" className="text-xs px-2 py-1 bg-white/5 text-gray-300 border-white/10">
                              {t}
                            </Badge>
                          ))}
                          {r.tags.length > 2 && (
                            <Badge variant="outline" className="text-xs px-2 py-1 bg-white/5 text-gray-400 border-white/10">
                              +{r.tags.length - 2}
                            </Badge>
                          )}
                        </div>
                      </div>
                    </div>
                  </div>

                  {/* Document Count */}
                  <div className="col-span-1 text-center">
                    <div className="flex items-center justify-center gap-1 text-gray-300">
                      <FileText className="w-4 h-4 text-blue-400" />
                      <span className="font-medium">{r.docCount}</span>
                    </div>
                  </div>

                  {/* Index Status */}
                  <div className="col-span-2">
                    <StatusBadge status={statusInfo.text} color={statusInfo.color} />
                  </div>

                  {/* Vector Dimension */}
                  <div className="col-span-2 text-center">
                    <div className="flex items-center justify-center gap-1 text-gray-300">
                      <Network className="w-4 h-4 text-purple-400" />
                      <span className="font-medium">{r.vectorDim}</span>
                    </div>
                  </div>

                  {/* Visibility */}
                  <div className="col-span-1 text-center">
                    <div className="flex items-center justify-center gap-1 text-gray-300">
                      {r.visibility === 'public' ? (
                        <Eye className="w-4 h-4 text-emerald-400" />
                      ) : (
                        <EyeOff className="w-4 h-4 text-gray-500" />
                      )}
                      <span className="text-sm font-medium">
                        {r.visibility === 'public' ? (isZh ? '公开' : 'Public') : (isZh ? '私有' : 'Private')}
                      </span>
                    </div>
                  </div>

                  {/* Updated Time */}
                  <div className="col-span-2 text-center">
                    <div className="flex items-center justify-center gap-1 text-gray-300">
                      <Calendar className="w-4 h-4 text-amber-400" />
                      <span className="text-sm font-medium">{r.updatedAt?.slice(0,10)}</span>
                    </div>
                  </div>
                </div>

                {/* Action Buttons */}
                <div className="mt-4 pt-4 border-t border-white/10 flex justify-end gap-2">
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={() => setUploadDialog({ open: true, collection: r })}
                    className="flex items-center gap-2 rounded-lg border-white/10 bg-white/5 hover:bg-white/10 text-gray-300 hover:text-white"
                  >
                    <Upload className="w-4 h-4" />
                    {isZh ? '上传' : 'Upload'}
                  </Button>
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={()=>onReindex(r.id)}
                    className="flex items-center gap-2 rounded-lg border-blue-500/20 bg-blue-500/5 hover:bg-blue-500/10 text-blue-400 hover:text-blue-300"
                  >
                    <RefreshCw className="w-4 h-4" />
                    {isZh ? '重建索引' : 'Reindex'}
                  </Button>
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={()=>onDelete(r.id)}
                    className="flex items-center gap-2 rounded-lg border-rose-500/20 bg-rose-500/5 hover:bg-rose-500/10 text-rose-400 hover:text-rose-300"
                  >
                    <Trash2 className="w-4 h-4" />
                    {isZh ? '删除' : 'Delete'}
                  </Button>
                </div>
              </GlassCard>
            </motion.div>
          );
        })}
      </div>

      {/* Upload Dialog */}
      {uploadDialog.open && uploadDialog.collection && (
        <UploadDialog
          open={uploadDialog.open}
          onClose={() => setUploadDialog({ open: false, collection: null })}
          collectionId={uploadDialog.collection.id}
          collectionName={uploadDialog.collection.name}
          projectId={uploadDialog.collection.projectId || projectId}
        />
      )}
    </div>
  );
}
