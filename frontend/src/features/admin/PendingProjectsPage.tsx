import { useEffect, useState } from 'react';
import { listPendingProjects, approveProject, rejectProject, type PendingProjectItem } from '../../services/admin';

export default function PendingProjectsPage() {
  const [items, setItems] = useState<PendingProjectItem[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [approving, setApproving] = useState<string | null>(null);
  const [rejecting, setRejecting] = useState<string | null>(null);

  const fetchData = async () => {
    try {
      setLoading(true);
      setError(null);
      const resp = await listPendingProjects(1, 50);
      setItems(resp.items || []);
    } catch (e: any) {
      setError(e?.message || 'failed');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchData();
  }, []);

  const onApprove = async (id: string) => {
    try {
      setApproving(id);
      await approveProject(id);
      await fetchData();
    } catch (e: any) {
      alert(e?.message || 'approve failed');
    } finally {
      setApproving(null);
    }
  };

  const onReject = async (id: string) => {
    const reason = prompt('拒绝原因（可选）：') || undefined;
    try {
      setRejecting(id);
      await rejectProject(id, reason);
      await fetchData();
    } catch (e: any) {
      alert(e?.message || 'reject failed');
    } finally {
      setRejecting(null);
    }
  };  return (
    <div className="p-6">
      <div className="flex items-center justify-between mb-4">
        <h1 className="text-lg font-semibold">待审项目</h1>
        <button onClick={fetchData} className="px-3 py-1.5 rounded border bg-white hover:bg-gray-50 text-sm">刷新</button>
      </div>
      {loading && <div className="text-gray-600">加载中...</div>}
      {error && <div className="text-red-600">{error}</div>}
      <div className="overflow-auto border rounded">
        <table className="min-w-full text-sm">
          <thead className="bg-gray-50 border-b">
            <tr>
              <th className="text-left p-2">项目名</th>
              <th className="text-left p-2">仓库</th>
              <th className="text-left p-2">Owner</th>
              <th className="text-left p-2">状态</th>
              <th className="text-right p-2">操作</th>
            </tr>
          </thead>
          <tbody>
            {items.map((p) => (
              <tr key={p.id} className="border-b">
                <td className="p-2">{p.name}</td>
                <td className="p-2">
                  {p.gitlab_repo_url ? (
                    <a className="text-blue-600 hover:underline" href={p.gitlab_repo_url} target="_blank" rel="noreferrer">{p.gitlab_repo_url}</a>
                  ) : '-'}
                </td>
                <td className="p-2">{p.owner_email || p.owner_user_id}</td>
                <td className="p-2">{p.status}</td>
                <td className="p-2 text-right">
                  <button
                    onClick={() => onApprove(p.id)}
                    disabled={approving === p.id}
                    className="px-3 py-1 rounded bg-green-600 text-white hover:bg-green-700 disabled:opacity-60 mr-2"
                  >{approving === p.id ? '通过中...' : '通过'}</button>
                  <button
                    onClick={() => onReject(p.id)}
                    disabled={rejecting === p.id}
                    className="px-3 py-1 rounded bg-red-600 text-white hover:bg-red-700 disabled:opacity-60"
                  >{rejecting === p.id ? '拒绝中...' : '拒绝'}</button>
                </td>
              </tr>
            ))}
            {items.length === 0 && !loading && (
              <tr>
                <td className="p-4 text-gray-500" colSpan={5}>暂无待审项目</td>
              </tr>
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}


