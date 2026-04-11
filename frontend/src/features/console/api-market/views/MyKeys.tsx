import React from 'react';
import { useLanguage } from '../../../../context/LanguageContext';
import { useApiMarketI18n } from '../i18n';
import { listKeys, type MarketKey, rotateKey, disableKey } from '../adapters/marketApi';

type Props = { projectId: string };

const MyKeys: React.FC<Props> = ({ projectId }) => {
  useLanguage();
  const { t } = useApiMarketI18n();
  const [loading, setLoading] = React.useState(false);
  const [items, setItems] = React.useState<MarketKey[]>([]);

  React.useEffect(() => {
    if (!projectId) { setItems([]); return; }
    setLoading(true);
    listKeys(projectId).then(setItems).finally(()=>setLoading(false));
  }, [projectId]);

  if (!projectId) return <div className="text-gray-500 text-sm">{t('select.project')}</div>;

  return (
    <div className="bg-white rounded-lg border border-gray-200 p-4">
      {/* 去掉子页面头部标题 */}
      {loading && <div className="text-gray-500 text-sm">{t('common.loading')}</div>}
      {!loading && items.length === 0 && <div className="text-gray-500 text-sm">{t('keys.empty')}</div>}
      {!loading && items.length > 0 && (
        <div className="overflow-auto">
          <table className="min-w-full text-sm">
            <thead>
              <tr className="text-left text-gray-500">
                <th className="py-2 pr-4">{t('keys.columns.api')}</th>
                <th className="py-2 pr-4">{t('keys.columns.key')}</th>
                <th className="py-2 pr-4">{t('keys.columns.status')}</th>
                <th className="py-2 pr-4">{t('keys.columns.createdAt')}</th>
                <th className="py-2 pr-4">{t('keys.columns.actions')}</th>
              </tr>
            </thead>
            <tbody>
              {items.map(k => (
                <tr key={k.id} className="border-t">
                  <td className="py-2 pr-4">{k.productName}</td>
                  <td className="py-2 pr-4">
                    <span className="px-2 py-1 bg-gray-100 rounded text-xs select-all">{k.maskedKey}</span>
                  </td>
                  <td className="py-2 pr-4">{k.status}</td>
                  <td className="py-2 pr-4">{new Date(k.createdAt).toLocaleString()}</td>
                  <td className="py-2 pr-4">
                    <div className="flex items-center gap-2">
                      <button className="h-7 px-2 rounded border text-xs" onClick={async()=>{ await rotateKey(k.id); setLoading(true); listKeys(projectId).then(setItems).finally(()=>setLoading(false)); }}>{t('keys.rotate')}</button>
                      <button className="h-7 px-2 rounded border text-xs" onClick={async()=>{ await disableKey(k.id); setLoading(true); listKeys(projectId).then(setItems).finally(()=>setLoading(false)); }}>{t('keys.disable')}</button>
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
};

export default MyKeys;


