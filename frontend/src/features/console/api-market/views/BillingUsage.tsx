import React from 'react';
import { useLanguage } from '../../../../context/LanguageContext';
import { useApiMarketI18n } from '../i18n';
import { getUsage, type UsagePoint } from '../adapters/marketApi';

type Props = { projectId: string };

const BillingUsage: React.FC<Props> = ({ projectId }) => {
  useLanguage();
  const { t } = useApiMarketI18n();
  const [loading, setLoading] = React.useState(false);
  const [points, setPoints] = React.useState<UsagePoint[]>([]);

  React.useEffect(() => {
    if (!projectId) { setPoints([]); return; }
    setLoading(true);
    getUsage(projectId).then(setPoints).finally(()=>setLoading(false));
  }, [projectId]);

  if (!projectId) return <div className="text-gray-500 text-sm">{t('select.project')}</div>;

  return (
    <div className="bg-white rounded-lg border border-gray-200 p-4">
      {/* 去掉子页面头部标题 */}
      {loading && <div className="text-gray-500 text-sm">{t('common.loading')}</div>}
      {!loading && points.length === 0 && <div className="text-gray-500 text-sm">{t('common.empty')}</div>}
      {!loading && points.length > 0 && (
        <div className="text-sm text-gray-700">
          {t('billing.placeholder')}
        </div>
      )}
    </div>
  );
};

export default BillingUsage;


