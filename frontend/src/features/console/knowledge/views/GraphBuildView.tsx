import { useEffect, useState } from 'react';
import { Button } from '../../../../components/ui/button';
import { Input } from '../../../../components/ui/input';
import { getGraphSnapshot } from '../adapters/api';
import { useLanguage } from '../../../../context/LanguageContext';

export default function GraphBuildView({ projectId }: { projectId: string }) {
  const [model, setModel] = useState('gpt-4o-mini');
  const [threshold, setThreshold] = useState(0.7);
  const [loading, setLoading] = useState(false);
  const [nodes, setNodes] = useState<Array<{id:string;type:string;label?:string}>>([]);
  const [edges, setEdges] = useState<Array<{s:string;t:string;type:string}>>([]);
  const { isZh } = useLanguage();

  useEffect(()=>{
    setLoading(true);
    getGraphSnapshot({ sample: 2000, projectId }).then(res => {
      setNodes(res.nodes || []);
      setEdges(res.edges || []);
    }).finally(()=>setLoading(false));
  }, [projectId]);

  return (
    <div className="grid grid-cols-12 gap-3">
      <div className="col-span-4 rounded-xl border bg-white/70 p-3">
        <div className="text-sm font-medium mb-2">{isZh ? '构建参数（项目：' : 'Build Params (project: '}<span className="font-mono">{projectId}</span>{isZh ? '）' : ')'}
        </div>
        <div className="space-y-2 text-sm">
          <div>
            <div className="text-xs text-slate-500 mb-1">{isZh ? '抽取模型' : 'Extraction model'}</div>
            <Input value={model} onChange={(e)=>setModel(e.target.value)} />
          </div>
          <div>
            <div className="text-xs text-slate-500 mb-1">{isZh ? '去重复阈值' : 'Dedup threshold'}</div>
            <Input type="number" step="0.05" value={threshold} onChange={(e)=>setThreshold(parseFloat(e.target.value||'0'))} />
          </div>
          <Button className="w-full">{isZh ? '启动构建（演示）' : 'Start build (demo)'}</Button>
        </div>
      </div>
      <div className="col-span-8 rounded-xl border bg-white/70 p-3">
        <div className="text-sm font-medium mb-2">{isZh ? '图谱预览' : 'Graph preview'}</div>
        <div className="h-64 rounded-lg bg-gradient-to-br from-slate-50 to-white border flex items-center justify-center text-slate-400">
          {loading ? (isZh ? '加载图谱…' : 'Loading graph…') : nodes.length === 0 ? (isZh ? '暂无数据（已回退 Mock）' : 'No data (mock)') : (isZh ? `节点 ${nodes.length} · 边 ${edges.length}` : `Nodes ${nodes.length} · Edges ${edges.length}`)}
        </div>
        <div className="mt-3 flex items-center gap-2">
          <Button variant="outline">{isZh ? '导出 CSV' : 'Export CSV'}</Button>
          <Button variant="outline">{isZh ? '导出 GraphML' : 'Export GraphML'}</Button>
        </div>
      </div>
    </div>
  );
}


