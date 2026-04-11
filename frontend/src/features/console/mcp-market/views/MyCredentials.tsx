import React from 'react';
import { useApiMarketI18n } from '../../api-market/i18n';
import { useLanguage } from '../../../../context/LanguageContext';
import { listCredentials, type McpCredential, createCredential, disableCredential } from '../adapters/mcpApi';

type Props = { projectId: string };

const MyCredentials: React.FC<Props> = ({ projectId }) => {
  const { t } = useApiMarketI18n();
  const { isZh } = useLanguage();
  const [loading, setLoading] = React.useState(false);
  const [items, setItems] = React.useState<McpCredential[]>([]);

  React.useEffect(()=>{
    if (!projectId) { setItems([]); return; }
    setLoading(true);
    listCredentials(projectId).then(setItems).finally(()=>setLoading(false));
  }, [projectId]);

  return (
    <div className="bg-white rounded-lg border border-gray-200 p-4">
      <div className="mb-3">
        <button className="h-8 px-3 rounded-md border" onClick={async()=>{ const r = await createCredential(projectId, 'demo-obsidian'); alert(`${isZh ? '新凭证(仅一次明文)：' : 'New credential (plaintext once): '}${r.apiKey}`); setLoading(true); listCredentials(projectId).then(setItems).finally(()=>setLoading(false)); }}>{isZh ? '生成凭证' : 'Create Credential'}</button>
      </div>
      {loading && <div className="text-gray-500 text-sm">{t('common.loading')}</div>}
      {!loading && items.length===0 && <div className="text-gray-500 text-sm">{t('common.empty')}</div>}
      {!loading && items.length>0 && (
        <div className="overflow-auto">
          <table className="min-w-full text-sm">
            <thead>
              <tr className="text-left text-gray-500">
                <th className="py-2 pr-4">{isZh ? '服务器' : 'Server'}</th>
                <th className="py-2 pr-4">{isZh ? '凭证' : 'Credential'}</th>
                <th className="py-2 pr-4">{isZh ? '状态' : 'Status'}</th>
                <th className="py-2 pr-4">{isZh ? '时间' : 'Time'}</th>
              </tr>
            </thead>
            <tbody>
              {items.map(c => (
                <tr key={c.id} className="border-t">
                  <td className="py-2 pr-4">{c.serverName}</td>
                  <td className="py-2 pr-4"><span className="px-2 py-1 bg-gray-100 rounded text-xs select-all">{c.maskedToken}</span></td>
                  <td className="py-2 pr-4">{c.status}</td>
                  <td className="py-2 pr-4">{new Date(c.createdAt).toLocaleString()}</td>
                  <td className="py-2 pr-4">
                    <button className="h-7 px-2 rounded border text-xs" onClick={async()=>{ await disableCredential(projectId, c.id); setLoading(true); listCredentials(projectId).then(setItems).finally(()=>setLoading(false)); }}>{isZh ? '禁用' : 'Disable'}</button>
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

export default MyCredentials;


