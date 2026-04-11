import { useState, useEffect } from 'react';
import axios from 'axios';

interface Mechanism {
  id: string;
  title: { zh: string; en: string };
  allocationPercentage: number;
  totalPool: number;
  currentDistributed: number;
  status: string;
}

interface Task {
  id: string;
  mechanismId: string;
  title: { zh: string; en: string };
  reward: number;
  difficulty: string;
  status: string;
}

export default function TokenEconomyMiningPage() {
  const [tab, setTab] = useState<'mechanisms' | 'tasks'>('mechanisms');
  const [mechanisms, setMechanisms] = useState<Mechanism[]>([]);
  const [tasks, setTasks] = useState<Task[]>([]);
  const [loading, setLoading] = useState(false);
  const [showForm, setShowForm] = useState(false);

  useEffect(() => {
    if (tab === 'mechanisms') loadMechanisms();
    else loadTasks();
  }, [tab]);

  const loadMechanisms = async () => {
    setLoading(true);
    try {
      const res = await axios.get('/v2/token-economy-mining/mechanisms');
      setMechanisms(res.data.mechanisms || []);
    } catch (err) {
      console.error('加载奖励机制失败:', err);
    }
    setLoading(false);
  };

  const loadTasks = async () => {
    setLoading(true);
    try {
      const res = await axios.get('/v2/token-economy-mining/tasks');
      setTasks(res.data.tasks || []);
    } catch (err) {
      console.error('加载任务失败:', err);
    }
    setLoading(false);
  };

  const createTask = async (data: any) => {
    try {
      await axios.post('/v2/admin/token-economy-mining/tasks', data);
      alert('任务创建成功');
      setShowForm(false);
      loadTasks();
    } catch (err: any) {
      alert('创建失败: ' + (err.response?.data?.error || err.message));
    }
  };

  return (
    <div className="p-4">
      <div className="flex items-center justify-between mb-4">
        <div className="flex gap-2">
          <button
            className={`px-4 py-2 rounded ${tab === 'mechanisms' ? 'bg-blue-600 text-white' : 'bg-gray-200'}`}
            onClick={() => setTab('mechanisms')}
          >
            奖励机制
          </button>
          <button
            className={`px-4 py-2 rounded ${tab === 'tasks' ? 'bg-blue-600 text-white' : 'bg-gray-200'}`}
            onClick={() => setTab('tasks')}
          >
            任务管理
          </button>
        </div>
        {tab === 'tasks' && (
          <button
            className="px-4 py-2 bg-green-600 text-white rounded"
            onClick={() => setShowForm(true)}
          >
            创建任务
          </button>
        )}
      </div>

      {loading ? (
        <div className="text-center py-8">加载中...</div>
      ) : tab === 'mechanisms' ? (
        <div className="grid gap-4">
          {mechanisms.map((m) => (
            <div key={m.id} className="border rounded p-4">
              <div className="flex justify-between items-start">
                <div>
                  <h3 className="font-bold text-lg">{m.title.zh}</h3>
                  <p className="text-sm text-gray-600">{m.title.en}</p>
                </div>
                <span className={`px-2 py-1 rounded text-sm ${m.status === 'active' ? 'bg-green-100 text-green-800' : 'bg-gray-100'}`}>
                  {m.status}
                </span>
              </div>
              <div className="mt-3 grid grid-cols-3 gap-4 text-sm">
                <div>
                  <span className="text-gray-600">分配比例:</span>
                  <span className="ml-2 font-medium">{m.allocationPercentage}%</span>
                </div>
                <div>
                  <span className="text-gray-600">总奖励池:</span>
                  <span className="ml-2 font-medium">{m.totalPool.toLocaleString()}</span>
                </div>
                <div>
                  <span className="text-gray-600">已分配:</span>
                  <span className="ml-2 font-medium">{m.currentDistributed.toLocaleString()}</span>
                </div>
              </div>
            </div>
          ))}
        </div>
      ) : (
        <div className="grid gap-4">
          {tasks.map((t) => (
            <div key={t.id} className="border rounded p-4">
              <div className="flex justify-between items-start">
                <div>
                  <h3 className="font-bold">{t.title.zh}</h3>
                  <p className="text-sm text-gray-600">{t.title.en}</p>
                </div>
                <div className="flex gap-2">
                  <span className={`px-2 py-1 rounded text-sm ${
                    t.difficulty === 'easy' ? 'bg-green-100 text-green-800' :
                    t.difficulty === 'medium' ? 'bg-yellow-100 text-yellow-800' :
                    'bg-red-100 text-red-800'
                  }`}>
                    {t.difficulty}
                  </span>
                  <span className={`px-2 py-1 rounded text-sm ${t.status === 'active' ? 'bg-blue-100 text-blue-800' : 'bg-gray-100'}`}>
                    {t.status}
                  </span>
                </div>
              </div>
              <div className="mt-2 text-sm">
                <span className="text-gray-600">奖励:</span>
                <span className="ml-2 font-medium text-green-600">{t.reward} AIZC</span>
              </div>
            </div>
          ))}
        </div>
      )}

      {showForm && (
        <TaskForm onSubmit={createTask} onCancel={() => setShowForm(false)} mechanisms={mechanisms} />
      )}
    </div>
  );
}

function TaskForm({ onSubmit, onCancel, mechanisms }: any) {
  const [data, setData] = useState({
    mechanismId: '',
    title: { zh: '', en: '' },
    description: { zh: '', en: '' },
    reward: 0,
    difficulty: 'medium',
    taskType: 'manual',
    validationType: 'auto',
    maxCompletions: null
  });

  return (
    <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center">
      <div className="bg-white rounded-lg p-6 w-full max-w-2xl max-h-[90vh] overflow-y-auto">
        <h2 className="text-xl font-bold mb-4">创建任务</h2>
        <div className="space-y-4">
          <div>
            <label className="block text-sm font-medium mb-1">奖励机制</label>
            <select
              className="w-full border rounded px-3 py-2"
              value={data.mechanismId}
              onChange={(e) => setData({ ...data, mechanismId: e.target.value })}
            >
              <option value="">选择机制</option>
              {mechanisms.map((m: Mechanism) => (
                <option key={m.id} value={m.id}>{m.title.zh}</option>
              ))}
            </select>
          </div>
          <div>
            <label className="block text-sm font-medium mb-1">标题(中文)</label>
            <input
              className="w-full border rounded px-3 py-2"
              value={data.title.zh}
              onChange={(e) => setData({ ...data, title: { ...data.title, zh: e.target.value } })}
            />
          </div>
          <div>
            <label className="block text-sm font-medium mb-1">标题(英文)</label>
            <input
              className="w-full border rounded px-3 py-2"
              value={data.title.en}
              onChange={(e) => setData({ ...data, title: { ...data.title, en: e.target.value } })}
            />
          </div>
          <div>
            <label className="block text-sm font-medium mb-1">描述(中文)</label>
            <textarea
              className="w-full border rounded px-3 py-2"
              rows={3}
              value={data.description.zh}
              onChange={(e) => setData({ ...data, description: { ...data.description, zh: e.target.value } })}
            />
          </div>
          <div>
            <label className="block text-sm font-medium mb-1">描述(英文)</label>
            <textarea
              className="w-full border rounded px-3 py-2"
              rows={3}
              value={data.description.en}
              onChange={(e) => setData({ ...data, description: { ...data.description, en: e.target.value } })}
            />
          </div>
          <div className="grid grid-cols-2 gap-4">
            <div>
              <label className="block text-sm font-medium mb-1">奖励金额</label>
              <input
                type="number"
                className="w-full border rounded px-3 py-2"
                value={data.reward}
                onChange={(e) => setData({ ...data, reward: Number(e.target.value) })}
              />
            </div>
            <div>
              <label className="block text-sm font-medium mb-1">难度</label>
              <select
                className="w-full border rounded px-3 py-2"
                value={data.difficulty}
                onChange={(e) => setData({ ...data, difficulty: e.target.value })}
              >
                <option value="easy">简单</option>
                <option value="medium">中等</option>
                <option value="hard">困难</option>
              </select>
            </div>
          </div>
          <div className="flex gap-2 justify-end">
            <button
              className="px-4 py-2 border rounded"
              onClick={onCancel}
            >
              取消
            </button>
            <button
              className="px-4 py-2 bg-blue-600 text-white rounded"
              onClick={() => onSubmit(data)}
            >
              创建
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}
