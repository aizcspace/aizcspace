import React from 'react';
import { Input } from '../../../components/ui/input';
import { Button } from '../../../components/ui/button';
import { useWizardStore } from '../store/wizardStore';

export const BasicInfoStep: React.FC = () => {
  const { draft, updateDraft, setCurrent } = useWizardStore();
  const b = draft.basic;

  return (
    <div className="space-y-4">
      <div>
        <label className="text-sm text-gray-600">项目名称</label>
        <Input value={b.name} onChange={(e) => updateDraft({ basic: { ...b, name: e.target.value } })} />
      </div>
      <div>
        <label className="text-sm text-gray-600">项目地址 Slug</label>
        <Input value={b.slug} onChange={(e) => updateDraft({ basic: { ...b, slug: e.target.value } })} />
      </div>
      <div>
        <label className="text-sm text-gray-600">简介</label>
        <Input value={b.brief} onChange={(e) => updateDraft({ basic: { ...b, brief: e.target.value } })} />
      </div>
      <div className="flex gap-2 justify-end">
        <Button variant="outline" onClick={() => setCurrent('token')}>下一步：代币配置</Button>
      </div>
    </div>
  );
};


