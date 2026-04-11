import { useEffect, useMemo, useState } from 'react';
import { useLanguage } from '../../../../context/LanguageContext';
import { listMyProjects } from '../../../../services/projects';

type ProjectItem = { id: string; name: string };

export default function ProjectDropdown({ value, onChange }: { value: string; onChange: (v: string)=>void }) {
  const [items, setItems] = useState<ProjectItem[]>([]);
  const { isZh } = useLanguage();

  useEffect(()=>{
    let cancelled = false;
    (async () => {
      try {
        const data = await listMyProjects({ page: 1, limit: 200 });
        const list = (data?.items || []) as any[];
        const mapped = list.map((p) => ({
          id: String(p.id || p.project_id),
          name: String(p.name || p.title || p.id || '-'),
        }));
        if (!cancelled) setItems(mapped);
      } catch {
        if (!cancelled) setItems([]);
      }
    })();
    return () => { cancelled = true; };
  }, []);

  const hasValue = useMemo(()=> items.some(i=>i.id===value) || value==='', [items, value]);

  return (
    <div className="flex items-center gap-2 whitespace-nowrap">
      <select
        className="h-9 px-2 pr-8 rounded-md border bg-white/80 text-sm w-[220px] truncate"
        aria-label={isZh ? '选择项目' : 'Select project'}
        title={isZh ? '选择项目' : 'Select project'}
        value={hasValue ? value : ''}
        onChange={(e)=>onChange(e.target.value)}
      >
        <option value="" disabled>{isZh ? '选择项目' : 'Select project'}</option>
        {items.map(p => (
          <option key={p.id} value={p.id} title={p.name}>{p.name}</option>
        ))}
      </select>
    </div>
  );
}


