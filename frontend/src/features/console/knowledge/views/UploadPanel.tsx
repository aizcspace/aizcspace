import { useEffect, useState } from 'react';
import { Button } from '../../../../components/ui/button';
import { Input } from '../../../../components/ui/input';
import { Textarea } from '../../../../components/ui/textarea';
import { useLanguage } from '../../../../context/LanguageContext';
import { listNamespaces, uploadDocument } from '../../../../services/knowledge';
import { apiClient } from '@/services/api';
import { toast } from 'sonner';
import { Loader2, Sparkles } from 'lucide-react';

export default function UploadPanel({ projectId: initialProjectId }: { projectId?: string }) {
  const [files, setFiles] = useState<File[]>([]);
  const [url, setUrl] = useState('');
  const [namespace, setNamespace] = useState<string>('');
  const [collectionId, setCollectionId] = useState<string>('');
  const [projectId, setProjectId] = useState<string>(initialProjectId || '');
  const [crawlDepth, setCrawlDepth] = useState(1);
  const [crawling, setCrawling] = useState(false);
  const { isZh } = useLanguage();
  const [namespaces, setNamespaces] = useState<Array<{ name: string; documentCount: number }>>([]);
  const [collections, setCollections] = useState<Array<{ id: string; name: string }>>([]);
  const [projects, setProjects] = useState<Array<{ id: string; name: string }>>([]);

  useEffect(() => {
    (async () => {
      try {
        const res = await apiClient.get('/v2/projects', { params: { page: 1, limit: 200 } });
        setProjects(res.data?.items || []);
      } catch {}
    })();
  }, []);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      if (!projectId) { setNamespaces([]); setCollections([]); return; }
      try {
        const res = await listNamespaces({ project_id: projectId });
        const list = res?.namespaces || [];
        if (!cancelled) setNamespaces(list);

        const colRes = await apiClient.get('/v1/knowledge/bases', {
          params: { projectId }
        });
        if (!cancelled) setCollections(colRes.data || []);
      } catch {
        if (!cancelled) { setNamespaces([]); setCollections([]); }
      }
    })();
    return () => { cancelled = true; };
  }, [projectId]);

  const handleAICrawl = async () => {
    const urls = url.split(/\n/).map(u => u.trim()).filter(Boolean);
    if (urls.length === 0) {
      toast.error(isZh ? '请输入URL' : 'Please input URLs');
      return;
    }
    if (!projectId) {
      toast.error(isZh ? '请选择项目' : 'Please select project');
      return;
    }
    if (!collectionId) {
      toast.error(isZh ? '请选择集合' : 'Please select collection');
      return;
    }

    setCrawling(true);
    try {
      const response = await apiClient.post('/v1/ingest/crawl', {
        urls,
        collection_id: collectionId,
        depth: crawlDepth,
        projectId
      });

      toast.success(isZh ? `AI抓取任务已启动，将生成MD文档并上传: ${response.data?.job_id}` : `AI crawl started, will generate MD and upload: ${response.data?.job_id}`);
      setUrl('');
    } catch (error: any) {
      toast.error(error.response?.data?.detail || (isZh ? 'AI抓取失败' : 'AI crawl failed'));
    } finally {
      setCrawling(false);
    }
  };

  return (
    <div className="space-y-4">
      {/* Project Selector */}
      <div className="rounded-xl border bg-white/70 p-3">
        <div className="text-sm font-medium mb-2">{isZh ? '选择项目' : 'Select Project'}</div>
        <select
          className="w-full h-10 rounded-md border bg-white/80 px-2 text-sm"
          value={projectId}
          onChange={(e) => setProjectId(e.target.value)}
        >
          <option value="">{isZh ? '请选择项目' : 'Select a project'}</option>
          {projects.map((p) => (
            <option key={p.id} value={p.id}>{p.name}</option>
          ))}
        </select>
      </div>

      <div className="grid grid-cols-12 gap-3">
      <div className="col-span-6 rounded-xl border bg-white/70 p-3">
        <div className="text-sm font-medium mb-2">{isZh ? '本地上传' : 'Local upload'}</div>

        <div className="mb-2">
          <div className="text-xs text-slate-500 mb-1">{isZh ? '目标集合' : 'Target Collection'}</div>
          <select
            className="w-full h-10 rounded-md border bg-white/80 px-2 text-sm"
            value={collectionId}
            onChange={(e) => setCollectionId(e.target.value)}
            disabled={!projectId}
          >
            <option value="">{isZh ? '选择集合' : 'Select Collection'}</option>
            {collections.map((c) => (
              <option key={c.id} value={c.id}>{c.name}</option>
            ))}
          </select>
        </div>

        <div className="mb-2">
          <div className="text-xs text-slate-500 mb-1">{isZh ? 'Namespace（可选）' : 'Namespace (Optional)'}</div>
          <Input
            placeholder={isZh ? '输入 namespace' : 'Enter namespace'}
            value={namespace}
            onChange={(e) => setNamespace(e.target.value)}
          />
        </div>

        <div
          className="h-40 rounded-lg border-2 border-dashed flex items-center justify-center text-slate-500 cursor-pointer hover:border-blue-400 transition-colors"
          onDragOver={(e) => { e.preventDefault(); }}
          onDrop={(e) => { e.preventDefault(); setFiles(Array.from(e.dataTransfer.files || [])); }}
          onClick={() => {
            const input = document.createElement('input');
            input.type = 'file';
            input.multiple = true;
            input.onchange = (e: any) => setFiles(Array.from(e.target.files || []));
            input.click();
          }}
        >
          {isZh ? '拖拽文件到此或点击选择' : 'Drag files here or click to choose'}
        </div>
        <div className="mt-2 text-xs text-slate-500">{isZh ? `已选 ${files.length} 个文件` : `${files.length} files selected`}</div>
        <div className="mt-2">
          <Button onClick={async () => {
            if (!projectId) { toast.error(isZh ? '请先选择项目' : 'Select project first'); return; }
            if (!collectionId) { toast.error(isZh ? '请选择集合' : 'Select collection'); return; }
            if (files.length === 0) { toast.error(isZh ? '请先选择文件' : 'Please select files'); return; }
            try {
              for (const f of files) {
                await uploadDocument(
                  f,
                  namespace.trim() ? { namespace: namespace.trim() } : undefined,
                  { project_id: projectId, collection_id: collectionId },
                );
              }
              toast.success(isZh ? '上传成功，后端将异步索引' : 'Uploaded. Backend will index asynchronously');
              setFiles([]);
            } catch {
              toast.error(isZh ? '提交失败' : 'Submit failed');
            }
          }}>{isZh ? '提交上传' : 'Upload'}</Button>
        </div>
      </div>

      <div className="col-span-6 rounded-xl border bg-white/70 p-3">
        <div className="flex items-center gap-2 mb-2">
          <Sparkles className="w-4 h-4 text-purple-500" />
          <div className="text-sm font-medium">{isZh ? 'AI 智能抓取' : 'AI Smart Crawl'}</div>
        </div>

        <div className="mb-2">
          <div className="text-xs text-slate-500 mb-1">{isZh ? '目标集合' : 'Target Collection'}</div>
          <select
            className="w-full h-10 rounded-md border bg-white/80 px-2 text-sm"
            value={collectionId}
            onChange={(e) => setCollectionId(e.target.value)}
            disabled={!projectId}
          >
            <option value="">{isZh ? '选择集合' : 'Select Collection'}</option>
            {collections.map((c) => (
              <option key={c.id} value={c.id}>{c.name}</option>
            ))}
          </select>
        </div>

        <div className="mb-2">
          <div className="text-xs text-slate-500 mb-1">{isZh ? '抓取深度' : 'Crawl Depth'}</div>
          <Input
            type="number"
            min="1"
            max="5"
            value={crawlDepth}
            onChange={(e) => setCrawlDepth(parseInt(e.target.value) || 1)}
          />
          <div className="text-[11px] text-slate-500 mt-1">
            {isZh ? 'AI 将自动发现并抓取子页面链接' : 'AI will auto-discover and crawl sub-page links'}
          </div>
        </div>

        <Textarea
          placeholder={isZh ? 'https://example.com/article\nhttps://example.com/docs\n\nAI 将智能抓取内容并提取子页面' : 'https://example.com/article\nhttps://example.com/docs\n\nAI will intelligently crawl content and extract sub-pages'}
          value={url}
          onChange={(e) => setUrl(e.target.value)}
          className="h-32 resize-none"
        />

        <div className="mt-2 flex gap-2">
          <Button
            variant="outline"
            onClick={() => {
              const example = 'https://docs.python.org/3/tutorial/\nhttps://react.dev/learn';
              setUrl(example);
            }}
          >
            {isZh ? '示例' : 'Example'}
          </Button>
          <Button
            onClick={handleAICrawl}
            disabled={crawling || !projectId}
            className="flex-1"
          >
            {crawling && <Loader2 className="w-4 h-4 mr-2 animate-spin" />}
            <Sparkles className="w-4 h-4 mr-2" />
            {isZh ? 'AI 智能抓取' : 'AI Smart Crawl'}
          </Button>
        </div>

        <div className="mt-2 text-[11px] text-slate-500 bg-purple-50 p-2 rounded">
          {isZh ? '💡 AI 将提取网页内容，生成格式化的 Markdown 文档，并自动上传到选定项目的 R2R 知识库' : '💡 AI extracts web content, generates formatted Markdown documents, and automatically uploads to the selected project\'s R2R knowledge base'}
        </div>
      </div>
    </div>
    </div>
  );
}
