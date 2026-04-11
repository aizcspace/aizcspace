import React from 'react';
import { useApiMarketI18n } from '../../api-market/i18n';
import { useLanguage } from '../../../../context/LanguageContext';
import { getUsage, type UsagePoint, getBilling, type BillingSummary } from '../adapters/mcpApi';

type Props = { projectId: string };

const BillingUsage: React.FC<Props> = ({ projectId }) => {
  const { t } = useApiMarketI18n();
  const { isZh } = useLanguage();
  const [loading, setLoading] = React.useState(false);
  const [series, setSeries] = React.useState<UsagePoint[]>([]);
  const [summary, setSummary] = React.useState<BillingSummary | null>(null);

  React.useEffect(()=>{
    if (!projectId) { setSeries([]); setSummary(null); return; }
    setLoading(true);
    Promise.all([getUsage(projectId), getBilling(projectId)])
      .then(([u,b])=>{ setSeries(u); setSummary(b); })
      .finally(()=>setLoading(false));
  }, [projectId]);

  return (
    <div className="bg-white rounded-lg border border-gray-200 p-4">
      {loading && <div className="text-gray-500 text-sm">{t('common.loading')}</div>}
      {!loading && (
        <div className="space-y-3 text-sm text-gray-700">
          {summary && (
            <div className="flex items-center gap-4">
              <div>{isZh ? '月份' : 'Month'}：{summary.month}</div>
              <div>{isZh ? '调用量' : 'Calls'}：{summary.totalCalls}</div>
              <div>{isZh ? '费用(R2R)' : 'Cost (R2R)'}：{summary.totalR2R}</div>
            </div>
          )}
          <div>
            <div className="text-xs text-gray-500 mb-2">{isZh ? '近 7 日调用量' : 'Last 7 days calls'}</div>
            <div className="grid grid-cols-7 gap-2">
              {series.map(p => (
                <div key={p.date} className="bg-gray-50 border rounded p-2 text-center">
                  <div className="text-[11px] text-gray-500">{p.date.slice(5)}</div>
                  <div className="font-medium">{p.calls}</div>
                </div>
              ))}
            </div>
          </div>
        </div>
      )}
    </div>
  );
};

export default BillingUsage;


