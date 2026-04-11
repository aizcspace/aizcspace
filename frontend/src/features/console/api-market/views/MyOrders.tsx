import React from 'react';
import { useLanguage } from '../../../../context/LanguageContext';
import { useApiMarketI18n } from '../i18n';
import { listOrders, type MarketOrder } from '../adapters/marketApi';

type Props = { projectId: string };

const MyOrders: React.FC<Props> = ({ projectId }) => {
  const { isZh } = useLanguage();
  const { t } = useApiMarketI18n();
  const [loading, setLoading] = React.useState(false);
  const [items, setItems] = React.useState<MarketOrder[]>([]);
  const [status, setStatus] = React.useState<''|'created'|'awaiting_payment'|'paid'|'active'|'expired'|'canceled'|'refunded'>('');

  React.useEffect(() => {
    if (!projectId) { setItems([]); return; }
    setLoading(true);
    listOrders(projectId).then(setItems).finally(()=>setLoading(false));
  }, [projectId]);

  if (!projectId) return <div className="text-gray-500 text-sm">{isZh ? '请选择项目' : 'Select a project'}</div>;

  return (
    <div className="bg-white rounded-lg border border-gray-200 p-4">
      {/* 去掉子页面头部标题，仅保留筛选与导出 */}
      <div className="flex items-center justify-end mb-3">
        <div className="flex items-center gap-2">
          <select className="h-9 px-2 rounded border text-sm" value={status} onChange={(e)=>setStatus(e.target.value as any)}>
            <option value="">{t('orders.allStatuses')}</option>
            <option value="created">created</option>
            <option value="awaiting_payment">awaiting_payment</option>
            <option value="paid">paid</option>
            <option value="active">active</option>
            <option value="expired">expired</option>
            <option value="canceled">canceled</option>
            <option value="refunded">refunded</option>
          </select>
          <button
            className="h-9 px-3 rounded-md border bg-white text-sm"
            onClick={()=>{
              const rows = [
                ['id','api','plan','amountR2R','status','createdAt'],
                ...items
                  .filter(o=>!status || o.status===status)
                  .map(o=>[o.id,o.productName,o.planName,String(o.amountR2R),o.status,new Date(o.createdAt).toISOString()])
              ];
              const csv = rows.map(r=>r.map(f=>`"${String(f).replaceAll('"','""')}"`).join(',')).join('\n');
              const blob = new Blob([csv], { type: 'text/csv;charset=utf-8;' });
              const url = URL.createObjectURL(blob);
              const a = document.createElement('a');
              a.href = url;
              a.download = `orders_${projectId}.csv`;
              a.click();
              URL.revokeObjectURL(url);
            }}
          >
            {t('orders.export')}
          </button>
        </div>
      </div>
      {loading && <div className="text-gray-500 text-sm">{t('common.loading')}</div>}
      {!loading && items.filter(o=>!status || o.status===status).length === 0 && <div className="text-gray-500 text-sm">{t('orders.empty')}</div>}
      {!loading && items.filter(o=>!status || o.status===status).length > 0 && (
        <div className="overflow-auto">
          <table className="min-w-full text-sm">
            <thead>
              <tr className="text-left text-gray-500">
                <th className="py-2 pr-4">{t('orders.columns.id')}</th>
                <th className="py-2 pr-4">{t('orders.columns.api')}</th>
                <th className="py-2 pr-4">{t('orders.columns.plan')}</th>
                <th className="py-2 pr-4">{t('orders.columns.amount')}</th>
                <th className="py-2 pr-4">{t('orders.columns.status')}</th>
                <th className="py-2 pr-4">{t('orders.columns.createdAt')}</th>
              </tr>
            </thead>
            <tbody>
              {items.filter(o=>!status || o.status===status).map(o => (
                <tr key={o.id} className="border-t">
                  <td className="py-2 pr-4">{o.id}</td>
                  <td className="py-2 pr-4">{o.productName}</td>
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


