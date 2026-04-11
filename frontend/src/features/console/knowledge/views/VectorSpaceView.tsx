import { useEffect, useMemo, useRef, useState } from 'react';
import { Button } from '../../../../components/ui/button';
import { getVectorProjection, type ProjectionPoint } from '../adapters/api';
import ReactECharts from 'echarts-for-react';
import 'echarts-gl';
import { useLanguage } from '../../../../context/LanguageContext';

export default function VectorSpaceView({ projectId }: { projectId: string }) {
  const { isZh } = useLanguage();
  const collections = useMemo(()=>[
    { id:'col-1', name:'kb-产品文档·zh-1536', provider:'r2r', collection:'kb_prod_zh_1536', dim:1536, metric:'cosine', docs:12800, status:'ready', default:true },
    { id:'col-2', name:'kb-技术博客·en-768', provider:'r2r', collection:'kb_blog_en_768', dim:768, metric:'cosine', docs:34200, status:'ready', default:false },
    { id:'col-3', name:'kb-客户FAQ·zh-1024', provider:'r2r', collection:'kb_faq_zh_1024', dim:1024, metric:'dot', docs:5600, status:'indexing', default:false },
  ], []);
  const [current, setCurrent] = useState('col-1');
  const [points, setPoints] = useState<ProjectionPoint[]>([]);
  const [loading, setLoading] = useState(false);
  const canvasRef = useRef<HTMLDivElement|null>(null);
  const [selectedPoint, setSelectedPoint] = useState<ProjectionPoint|null>(null);
  const [brushedIds, setBrushedIds] = useState<string[]>([]);

  useEffect(()=>{
    let cancelled = false;
    setLoading(true);
    setPoints([]);
    getVectorProjection({ collectionId: current, method: 'umap', n: 3000, seed: 42, projectId })
      .then((res)=>{ if (!cancelled) setPoints(res.points); })
      .finally(()=>{ if (!cancelled) setLoading(false); });
    return () => { cancelled = true; };
  }, [current, projectId]);

  const c = collections.find(x=>x.id===current) || collections[0];

  const option = useMemo(() => {
    const data = points.map(p => [p.x, p.y, p.meta?.len || 512, p.colorKey]);
    return {
      tooltip: {
        show: true,
        formatter: (params: any) => {
          const [x, y, len, colorKey] = params.value || [];
          return `x:${x?.toFixed?.(2)} y:${y?.toFixed?.(2)}<br/>len:${len} ${String(colorKey)}`;
        }
      },
      xAxis: { type: 'value', show: false },
      yAxis: { type: 'value', show: false },
      animation: false,
      brush: { toolbox: ['rect','polygon','clear'], xAxisIndex: 'all', yAxisIndex: 'all' },
      series: [
        {
          type: 'scatterGL',
          progressive: 1e5,
          symbolSize: (val: any[]) => {
            const len = val?.[2] ?? 512;
            return Math.max(2, Math.min(8, (len / 1024) * 6));
          },
          itemStyle: {
            opacity: 0.75
          },
          data,
          encode: { x: 0, y: 1 }
        }
      ]
    } as any;
  }, [points]);

  return (
    <div className="space-y-3">
      <div className="grid grid-cols-12 gap-3">
        <div className="col-span-7 rounded-xl border bg-white/70 p-3">
          <div className="text-sm font-medium mb-2">{isZh ? '合集列表' : 'Collections'}</div>
          <div className="divide-y">
            {collections.map(col => (
              <div key={col.id} className="flex items-center justify-between py-2 px-2 hover:bg-gray-50 rounded-lg">
                <div>
                  <div className="text-sm font-medium text-slate-800">{col.name}</div>
                  <div className="text-xs text-slate-500">{col.provider}:{col.collection} · dim {col.dim} · {col.metric} · {col.docs} docs</div>
                </div>
                <div className="flex items-center gap-2">
                  {!col.default ? (
                    <Button size="sm" variant="outline" onClick={()=>setCurrent(col.id)}>{isZh ? '设为默认' : 'Set default'}</Button>
                  ) : (
                    <span className="text-xs text-emerald-600">{isZh ? '默认' : 'Default'}</span>
                  )}
                </div>
              </div>
            ))}
          </div>
        </div>
        <div className="col-span-5 rounded-xl border bg-white/70 p-3">
          <div className="text-sm font-medium mb-2">{isZh ? '统计（关联项目：' : 'Stats (project: '}<span className="font-mono">{projectId}</span>{isZh ? '）' : ')'}
          </div>
          <div className="text-sm text-slate-700 space-y-1">
            <div>{isZh ? '当前默认：' : 'Default: '}<span className="font-medium">{c.name}</span></div>
            <div>{isZh ? '维度：' : 'Dim: '}{c.dim} · {isZh ? '度量：' : 'metric: '}{c.metric}</div>
            <div>{isZh ? '文档：' : 'Docs: '}{c.docs.toLocaleString()}</div>
            <div>{isZh ? '状态：' : 'Status: '}{c.status}</div>
          </div>
          <div className="mt-3 text-xs text-slate-500">{isZh ? 'UMAP/T‑SNE 散点（ECharts GL）；>150k 自动切换 deck.gl' : 'UMAP/T‑SNE scatter (ECharts GL); switch to deck.gl when >150k'}</div>
          <div className="mt-3">
            <div className="h-64 rounded-lg border bg-white/70" ref={canvasRef}>
              {loading ? (
                <div className="w-full h-full flex items-center justify-center text-xs text-slate-500">{isZh ? '加载投影…' : 'Loading projection…'}</div>
              ) : points.length === 0 ? (
                <div className="w-full h-full flex items-center justify-center text-xs text-slate-500">{isZh ? '暂无数据（已自动回退 Mock，检查 API 或网络）' : 'No data (fallback to mock, check API/network)'}</div>
              ) : (
                <ReactECharts
                  key={`${current}-${points.length}`}
                  style={{ height: '100%', width: '100%' }}
                  option={option}
                  notMerge
                  lazyUpdate
                  onEvents={{
                    click: (p: any) => {
                      const idx = p?.dataIndex;
                      if (idx != null) setSelectedPoint(points[idx]);
                    },
                    brushselected: (e: any) => {
                      try {
                        const brushComponent = e.batch?.[0];
                        const selected = (brushComponent?.selected?.[0]?.dataIndex || []).map((i:number)=> points[i]?.id).filter(Boolean);
                        setBrushedIds(selected);
                      } catch {}
                    }
                  }}
                />
              )}
            </div>
          </div>
        </div>
        {/* 右侧抽屉（点选详情） */}
        {selectedPoint && (
          <div className="rounded-xl border bg-white/70 p-3">
            <div className="text-sm font-medium mb-2">{isZh ? '选中点' : 'Selected point'}</div>
            <div className="text-xs text-slate-600 space-y-1">
              <div>{isZh ? 'ID：' : 'ID: '}{selectedPoint.id}</div>
              <div>{isZh ? '语言/来源：' : 'Lang/Source: '}{selectedPoint.meta?.lang}/{selectedPoint.meta?.source}</div>
              <div>{isZh ? '长度：' : 'Len: '}{selectedPoint.meta?.len}</div>
            </div>
            <div className="mt-2 text-xs text-slate-500">{isZh ? '操作：在图谱中高亮（预留）｜查看来源任务（预留）' : 'Actions: highlight in graph (TBD) | view source job (TBD)'}</div>
            <div className="mt-2">
              <button className="text-xs text-blue-600" onClick={()=>setSelectedPoint(null)}>{isZh ? '关闭' : 'Close'}</button>
            </div>
          </div>
        )}
        {brushedIds.length>0 && (
          <div className="rounded-xl border bg-white/70 p-3">
            <div className="text-sm font-medium mb-2">{isZh ? `已刷选 ${brushedIds.length} 个点` : `${brushedIds.length} points selected`}</div>
            <div className="text-xs text-slate-500">{isZh ? '可用于评测/导出（预留）' : 'Usable for eval/export (TBD)'}</div>
          </div>
        )}
      </div>
    </div>
  );
}


