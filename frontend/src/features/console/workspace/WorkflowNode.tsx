import { memo, useState } from 'react';
import { Handle, Position } from 'reactflow';
import { Settings, Edit2 } from 'lucide-react';

export interface WorkflowNodeData {
  label: string;
  type: string;
  config?: any;
  onChange?: (patch: any) => void;
}

function Chip({ label }: { label: string }) {
  return <span className="px-2 py-0.5 rounded-full text-[10px] bg-slate-100 text-slate-600 border">{label}</span>;
}

export default memo(function WorkflowNode({ data, selected }: { data: WorkflowNodeData; selected: boolean }) {
  const [editing, setEditing] = useState(false);
  const [name, setName] = useState<string>(data.label || 'Node');
  const retry = data.config?.retry?.max ?? 3;
  const timeout = data.config?.timeoutSec ?? 1800;
  const conc = data.config?.concurrency ?? 1;

  const commitName = () => {
    setEditing(false);
    if (data.onChange) data.onChange({ label: name });
  };

  const updateField = (k: 'retry' | 'timeoutSec' | 'concurrency', v: number) => {
    if (!data.onChange) return;
    if (k === 'retry') data.onChange({ config: { ...data.config, retry: { ...(data.config?.retry||{}), max: v } } });
    if (k === 'timeoutSec') data.onChange({ config: { ...data.config, timeoutSec: v } });
    if (k === 'concurrency') data.onChange({ config: { ...data.config, concurrency: v } });
  };

  return (
    <div className={`rounded-xl border bg-white/90 backdrop-blur px-3 py-2 shadow-sm min-w-[180px] ${selected ? 'ring-2 ring-blue-400' : 'ring-1 ring-slate-200'}`}>
      <div className="flex items-center gap-2">
        <div className="text-[11px] px-1.5 py-0.5 rounded bg-blue-50 text-blue-600 border">{data.type}</div>
        {editing ? (
          <input className="text-sm font-medium bg-white/0 flex-1 outline-none" value={name} onChange={(e)=>setName(e.target.value)} onBlur={commitName} autoFocus />
        ) : (
          <div className="text-sm font-medium text-slate-800 flex-1 truncate" onDoubleClick={()=>setEditing(true)} title="双击编辑名称">
            {name}
          </div>
        )}
        <button className="text-slate-400 hover:text-slate-600" onClick={()=>setEditing(true)} title="编辑名称"><Edit2 className="w-3.5 h-3.5"/></button>
      </div>
      <div className="mt-2 flex items-center gap-1 flex-wrap">
        <Chip label={`重试 ${retry}`}/>
        <Chip label={`超时 ${timeout}s`}/>
        <Chip label={`并发 ${conc}`}/>
        <button className="ml-auto text-slate-400 hover:text-slate-600" onClick={()=>{
          const v = prompt('设置重试/超时/并发，格式: retry,timeoutSec,concurrency', `${retry},${timeout},${conc}`);
          if (!v) return; const [r,t,c] = v.split(',');
          updateField('retry', Number(r));
          updateField('timeoutSec', Number(t));
          updateField('concurrency', Number(c));
        }} title="快速设置"><Settings className="w-3.5 h-3.5"/></button>
      </div>

      <Handle type="target" position={Position.Left} className="!w-2 !h-2 !bg-blue-400" />
      <Handle type="source" position={Position.Right} className="!w-2 !h-2 !bg-blue-400" />
      <Handle type="target" position={Position.Top} className="!w-2 !h-2 !bg-blue-400" />
      <Handle type="source" position={Position.Bottom} className="!w-2 !h-2 !bg-blue-400" />
    </div>
  );
});
