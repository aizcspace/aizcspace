import { useMemo } from 'react';
import { Input } from '../../../../components/ui/input';

export default function ProjectPicker({ value, onChange }: { value: string; onChange: (v: string)=>void }) {
  // 占位：可替换为真正的 ProjectSwitcher
  const placeholder = useMemo(()=> value || 'proj-placeholder', [value]);
  return (
    <Input className="h-9" placeholder="projectId" value={placeholder} onChange={(e)=>onChange(e.target.value)} />
  );
}










