import React from 'react';
import { useWizardStore } from '../store/wizardStore';
import type { WizardStep } from '../store/wizardStore';
import { Card } from '../../../components/ui/card';
import { Button } from '../../../components/ui/button';

const steps: { key: WizardStep; title: string }[] = [
  { key: 'basic', title: '基本信息' },
  { key: 'token', title: '代币配置' },
  { key: 'round', title: '轮次配置' },
  { key: 'whitelist', title: '白名单/KYC' },
  { key: 'payment', title: '支付与结算' },
  { key: 'review', title: '审核与发布' },
];

export const WizardShell: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const { current, setCurrent, saving, lastSavedAt } = useWizardStore();

  return (
    <div className="p-6 space-y-4">
      <Card className="p-4 flex items-center justify-between">
        <div className="font-semibold">发行向导</div>
        <div className="text-sm text-gray-500">
          {saving ? '保存中…' : lastSavedAt ? `已保存 · ${new Date(lastSavedAt).toLocaleTimeString()}` : '未保存'}
        </div>
      </Card>

      <div className="grid grid-cols-1 lg:grid-cols-12 gap-4">
        <Card className="lg:col-span-3 p-3">
          <div className="space-y-2">
            {steps.map((s) => (
              <Button
                key={s.key}
                variant={current === s.key ? 'default' : 'outline'}
                className="w-full justify-start"
                onClick={() => setCurrent(s.key)}
              >
                {s.title}
              </Button>
            ))}
          </div>
        </Card>

        <Card className="lg:col-span-9 p-4 min-h-[480px]">
          {children}
        </Card>
      </div>
    </div>
  );
};


