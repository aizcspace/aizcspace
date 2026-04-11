import React, { useState, useEffect } from 'react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import { Lock, Unlock, TrendingUp, RefreshCw } from 'lucide-react';
import { useLanguage } from '@/context/LanguageContext';
import { apiClient } from '@/services/api';

interface StakingPosition {
  id: string;
  token: string;
  amount: number;
  stakedAmount: number;
  rewardAmount: number;
  apy: number;
  duration: number;
  startTime: string;
  endTime: string;
  status: string;
  autoCompound: boolean;
}

const StakingPanel: React.FC = () => {
  const { isZh } = useLanguage();
  const [positions, setPositions] = useState<StakingPosition[]>([]);
  const [loading, setLoading] = useState(false);
  const [staking, setStaking] = useState(false);
  const [showStakeForm, setShowStakeForm] = useState(false);

  const [stakeToken, setStakeToken] = useState('AIZC');
  const [stakeAmount, setStakeAmount] = useState('');
  const [stakeDuration, setStakeDuration] = useState('90');

  const fetchPositions = async () => {
    setLoading(true);
    try {
      // 先尝试从Go网关获取链上数据
      const userInfoResponse = await apiClient.get('/v2/aptos/staking/user_info');
      if (userInfoResponse.data && userInfoResponse.data.exists) {
        // 转换链上数据为前端格式
        setPositions([{
          id: '1',
          token: 'AIZC',
          amount: parseFloat(userInfoResponse.data.amount || 0),
          stakedAmount: parseFloat(userInfoResponse.data.amount || 0),
          rewardAmount: parseFloat(userInfoResponse.data.reward_accrued || 0) / 1e8,
          apy: 15,
          duration: parseInt(userInfoResponse.data.lock_weeks || 0) * 7,
          startTime: new Date().toISOString(),
          endTime: new Date(parseInt(userInfoResponse.data.unlock_ts || 0) * 1000).toISOString(),
          status: 'active',
          autoCompound: false
        }]);
      } else {
        setPositions([]);
      }
    } catch (error) {
      console.error('Failed to fetch staking positions:', error);
      setPositions([]);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchPositions();
  }, []);

  const handleStake = async () => {
    if (!stakeAmount || !stakeDuration) return;

    setStaking(true);
    try {
      // 调用Go网关代理API
      const response = await apiClient.post('/v2/aptos/staking/stake', {
        amount: stakeAmount,
        lock_weeks: Math.floor(parseInt(stakeDuration) / 7)
      });
      console.log('Stake success:', response.data);
      await fetchPositions();
      setShowStakeForm(false);
      setStakeAmount('');
    } catch (error: any) {
      console.error('Failed to stake:', error);
      alert(error?.response?.data?.detail || error?.response?.data?.error || 'Stake failed');
    } finally {
      setStaking(false);
    }
  };

  const handleUnstake = async (positionId: string) => {
    try {
      // 调用Go网关代理API
      const response = await apiClient.post('/v2/aptos/staking/unstake', {});
      console.log('Unstake success:', response.data);
      await fetchPositions();
    } catch (error: any) {
      console.error('Failed to unstake:', error);
      alert(error?.response?.data?.detail || error?.response?.data?.error || 'Unstake failed');
    }
  };

  const getApyColor = (apy: number) => {
    if (apy >= 15) return 'text-green-600';
    if (apy >= 10) return 'text-blue-600';
    return 'text-gray-600';
  };

  return (
    <div className="space-y-6">
      <Card>
        <CardHeader>
          <div className="flex items-center justify-between">
            <CardTitle className="flex items-center gap-2">
              <Lock className="w-5 h-5" />
              {isZh ? '质押仓位' : 'Staking Positions'}
            </CardTitle>
            <div className="flex gap-2">
              <Button variant="outline" size="sm" onClick={fetchPositions} disabled={loading}>
                <RefreshCw className={`h-4 w-4 mr-2 ${loading ? 'animate-spin' : ''}`} />
                {isZh ? '刷新' : 'Refresh'}
              </Button>
              <Button size="sm" onClick={() => setShowStakeForm(!showStakeForm)}>
                <Lock className="h-4 w-4 mr-2" />
                {isZh ? '质押' : 'Stake'}
              </Button>
            </div>
          </div>
        </CardHeader>
        <CardContent>
          {showStakeForm && (
            <div className="mb-6 p-4 border rounded-lg bg-gray-50">
              <h3 className="font-medium mb-4">{isZh ? '新建质押' : 'New Stake'}</h3>
              <div className="space-y-4">
                <div>
                  <label className="text-sm text-gray-600 mb-1 block">
                    {isZh ? '代币' : 'Token'}
                  </label>
                  <select
                    value={stakeToken}
                    onChange={(e) => setStakeToken(e.target.value)}
                    className="w-full px-3 py-2 border rounded-md"
                  >
                    <option value="AIZC">AIZC</option>
                    <option value="USDT">USDT</option>
                    <option value="USDC">USDC</option>
                  </select>
                </div>
                <div>
                  <label className="text-sm text-gray-600 mb-1 block">
                    {isZh ? '数量' : 'Amount'}
                  </label>
                  <Input
                    type="number"
                    value={stakeAmount}
                    onChange={(e) => setStakeAmount(e.target.value)}
                    placeholder="0.0"
                  />
                </div>
                <div>
                  <label className="text-sm text-gray-600 mb-1 block">
                    {isZh ? '期限（天）' : 'Duration (days)'}
                  </label>
                  <select
                    value={stakeDuration}
                    onChange={(e) => setStakeDuration(e.target.value)}
                    className="w-full px-3 py-2 border rounded-md"
                  >
                    <option value="30">30 {isZh ? '天' : 'days'} (5% APY)</option>
                    <option value="90">90 {isZh ? '天' : 'days'} (7% APY)</option>
                    <option value="180">180 {isZh ? '天' : 'days'} (10% APY)</option>
                    <option value="365">365 {isZh ? '天' : 'days'} (15% APY)</option>
                  </select>
                </div>
                <div className="flex gap-2">
                  <Button onClick={handleStake} disabled={staking} className="flex-1">
                    {staking ? (
                      <RefreshCw className="h-4 w-4 mr-2 animate-spin" />
                    ) : (
                      <Lock className="h-4 w-4 mr-2" />
                    )}
                    {isZh ? '确认质押' : 'Confirm Stake'}
                  </Button>
                  <Button variant="outline" onClick={() => setShowStakeForm(false)}>
                    {isZh ? '取消' : 'Cancel'}
                  </Button>
                </div>
              </div>
            </div>
          )}

          <div className="space-y-4">
            {positions.map((position) => (
              <div key={position.id} className="border rounded-lg p-4">
                <div className="flex items-start justify-between mb-3">
                  <div>
                    <div className="flex items-center gap-2 mb-1">
                      <h3 className="font-semibold">{position.token}</h3>
                      <Badge variant={position.status === 'active' ? 'default' : 'outline'}>
                        {position.status}
                      </Badge>
                    </div>
                    <div className="text-sm text-gray-600">
                      {isZh ? '质押数量' : 'Staked'}: {position.stakedAmount.toLocaleString()} {position.token}
                    </div>
                  </div>
                  <div className="text-right">
                    <div className={`text-2xl font-bold ${getApyColor(position.apy)}`}>
                      {position.apy}%
                    </div>
                    <div className="text-xs text-gray-500">APY</div>
                  </div>
                </div>

                <div className="grid grid-cols-2 gap-4 mb-3 text-sm">
                  <div>
                    <span className="text-gray-500">{isZh ? '奖励' : 'Rewards'}:</span>
                    <span className="ml-2 font-medium text-green-600">
                      +{position.rewardAmount.toFixed(4)} {position.token}
                    </span>
                  </div>
                  <div>
                    <span className="text-gray-500">{isZh ? '期限' : 'Duration'}:</span>
                    <span className="ml-2 font-medium">{position.duration} {isZh ? '天' : 'days'}</span>
                  </div>
                  <div>
                    <span className="text-gray-500">{isZh ? '开始时间' : 'Start'}:</span>
                    <span className="ml-2">{new Date(position.startTime).toLocaleDateString()}</span>
                  </div>
                  <div>
                    <span className="text-gray-500">{isZh ? '结束时间' : 'End'}:</span>
                    <span className="ml-2">{new Date(position.endTime).toLocaleDateString()}</span>
                  </div>
                </div>

                {position.status === 'active' && (
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={() => handleUnstake(position.id)}
                    className="w-full"
                  >
                    <Unlock className="h-4 w-4 mr-2" />
                    {isZh ? '解除质押' : 'Unstake'}
                  </Button>
                )}
              </div>
            ))}
            {positions.length === 0 && !loading && (
              <div className="text-center py-8 text-gray-500">
                {isZh ? '暂无质押仓位' : 'No staking positions'}
              </div>
            )}
          </div>
        </CardContent>
      </Card>
    </div>
  );
};

export default StakingPanel;
