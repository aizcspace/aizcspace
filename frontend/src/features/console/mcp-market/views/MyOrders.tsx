import React from 'react';
import { useApiMarketI18n } from '../../api-market/i18n';
import { useLanguage } from '../../../../context/LanguageContext';
import { listOrders, type McpOrder } from '../adapters/mcpApi';

type Props = { projectId: string };

const MyOrders: React.FC<Props> = ({ projectId }) => {
  const { t } = useApiMarketI18n();
  const { isZh } = useLanguage();
  const [loading, setLoading] = React.useState(false);
  const [items, setItems] = React.useState<McpOrder[]>([]);

  React.useEffect(()=>{
    if (!projectId) { setItems([]); return; }
    setLoading(true);
    listOrders(projectId).then(setItems).finally(()=>setLoading(false));
  }, [projectId]);

  return (
    <div className="bg-white rounded-lg border border-gray-200 p-4">
      {loading && <div className="text-gray-500 text-sm">{t('common.loading')}</div>}
      {!loading && items.length===0 && <div className="text-gray-500 text-sm">{t('common.empty')}</div>}
      {!loading && items.length>0 && (
        <div className="overflow-auto">
          <table className="min-w-full text-sm">
            <thead>
              <tr className="text-left text-gray-500">
                <th className="py-2 pr-4">{isZh ? '服务器' : 'Server'}</th>
                <th className="py-2 pr-4">{isZh ? '套餐' : 'Plan'}</th>
                <th className="py-2 pr-4">{isZh ? '金额(R2R)' : 'Amount (R2R)'}</th>
                <th className="py-2 pr-4">{isZh ? '状态' : 'Status'}</th>
                <th className="py-2 pr-4">{isZh ? '时间' : 'Time'}</th>
              </tr>
            </thead>
            <tbody>
              {items.map(o => (
                <tr key={o.id} className="border-t">
                  <td className="py-2 pr-4">{o.serverName}</td>
                  <td className="py-2 pr-4">{o.planName}</td>
                  <td className="py-2 pr-4">{o.amountR2R}</td>
                  <td className="py-2 pr-4">{o.status}</td>
                  <td className="py-2 pr-4">{new Date(o.createdAt).toLocaleString()}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
};

export default MyOrders;


