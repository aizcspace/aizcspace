import { useEffect, useState } from 'react';
import { tauriApi, MinerInfo, SystemInfo } from '../services/tauri';
import { Activity, Cpu, HardDrive, Network } from 'lucide-react';

export default function Dashboard() {
  const [miner, setMiner] = useState<MinerInfo | null>(null);
  const [systemInfo, setSystemInfo] = useState<SystemInfo | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    loadData();
    const interval = setInterval(loadData, 5000);
    return () => clearInterval(interval);
  }, []);

  const loadData = async () => {
    try {
      const [minerData, sysData] = await Promise.all([
        tauriApi.getMinerInfo(),
        tauriApi.getSystemInfo(),
      ]);
      setMiner(minerData);
      setSystemInfo(sysData);
    } catch (error) {
      console.error('Failed to load data:', error);
    } finally {
      setLoading(false);
    }
  };

  if (loading) {
    return (
      <div className="flex items-center justify-center h-screen">
        <div className="text-lg">Loading...</div>
      </div>
    );
  }

  return (
    <div className="container mx-auto p-6">
      <h1 className="text-3xl font-bold mb-6">GAAS Miner Dashboard</h1>

      {/* Miner Info */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4 mb-6">
        <div className="bg-card p-4 rounded-lg border">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-muted-foreground">Status</p>
              <p className="text-2xl font-bold capitalize">{miner?.status}</p>
            </div>
            <Activity className="h-8 w-8 text-primary" />
          </div>
        </div>

        <div className="bg-card p-4 rounded-lg border">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-muted-foreground">Models</p>
              <p className="text-2xl font-bold">{miner?.models.length || 0}</p>
            </div>
            <HardDrive className="h-8 w-8 text-primary" />
          </div>
        </div>

        <div className="bg-card p-4 rounded-lg border">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-muted-foreground">Earnings</p>
              <p className="text-2xl font-bold">{miner?.earnings.toFixed(4)} AIT</p>
            </div>
            <Network className="h-8 w-8 text-primary" />
          </div>
        </div>

        <div className="bg-card p-4 rounded-lg border">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-muted-foreground">Reputation</p>
              <p className="text-2xl font-bold">{miner?.reputation.toFixed(2)}</p>
            </div>
            <Activity className="h-8 w-8 text-primary" />
          </div>
        </div>
      </div>

      {/* System Info */}
      {systemInfo && (
        <div className="bg-card p-6 rounded-lg border mb-6">
          <h2 className="text-xl font-semibold mb-4">System Monitor</h2>
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <div className="flex items-center justify-between mb-2">
                <span className="text-sm text-muted-foreground">CPU Usage</span>
                <span className="text-sm font-medium">{systemInfo.cpu_usage.toFixed(1)}%</span>
              </div>
              <div className="w-full bg-secondary rounded-full h-2">
                <div
                  className="bg-primary h-2 rounded-full"
                  style={{ width: `${systemInfo.cpu_usage}%` }}
                />
              </div>
            </div>

            <div>
              <div className="flex items-center justify-between mb-2">
                <span className="text-sm text-muted-foreground">Memory Usage</span>
                <span className="text-sm font-medium">
                  {(systemInfo.memory_usage / 1024 / 1024 / 1024).toFixed(1)} GB /
                  {(systemInfo.memory_total / 1024 / 1024 / 1024).toFixed(1)} GB
                </span>
              </div>
              <div className="w-full bg-secondary rounded-full h-2">
                <div
                  className="bg-primary h-2 rounded-full"
                  style={{
                    width: `${(systemInfo.memory_usage / systemInfo.memory_total) * 100}%`,
                  }}
                />
              </div>
            </div>
          </div>
        </div>
      )}

      {/* Models List */}
      <div className="bg-card p-6 rounded-lg border">
        <h2 className="text-xl font-semibold mb-4">Deployed Models</h2>
        {miner?.models.length === 0 ? (
          <p className="text-muted-foreground">No models deployed yet.</p>
        ) : (
          <div className="space-y-2">
            {miner?.models.map((model) => (
              <div key={model.id} className="flex items-center justify-between p-3 bg-secondary rounded">
                <div>
                  <p className="font-medium">{model.name}</p>
                  <p className="text-sm text-muted-foreground">{model.model_type}</p>
                </div>
                <div className="text-right">
                  <p className="text-sm font-medium capitalize">{model.status}</p>
                  <p className="text-sm text-muted-foreground">{model.price} AIT</p>
                </div>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}
