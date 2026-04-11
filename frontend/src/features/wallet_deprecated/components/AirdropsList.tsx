import React, { useState, useEffect } from 'react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Gift, Clock, CheckCircle, RefreshCw } from 'lucide-react';
import { useLanguage } from '@/context/LanguageContext';
import { apiClient } from '@/services/api';

interface Airdrop {
  id: string;
  name: string;
  symbol: string;
  description: string;
  totalAmount: number;
  claimedAmount: number;
  remainingAmount: number;
  startTime: string;
  endTime: string;
  status: string;
  logoUrl?: string;
}

interface ClaimedAirdrop {
  id: string;
  airdropId: string;
  name: string;
  symbol: string;
  amount: number;
  claimedAt: string;
  status: string;
}

const AirdropsList: React.FC = () => {
  const { isZh } = useLanguage();
  const [airdrops, setAirdrops] = useState<Airdrop[]>([]);
  const [claimed, setClaimed] = useState<ClaimedAirdrop[]>([]);
  const [loading, setLoading] = useState(false);
  const [claiming, setClaiming] = useState<string | null>(null);

  const fetchAirdrops = async () => {
    setLoading(true);
    try {
      const [airdropsRes, claimedRes] = await Promise.all([
        apiClient.get('/v2/airdrops', { status: 'active' }),
        apiClient.get('/v2/airdrops/claimed')
      ]);
      setAirdrops(airdropsRes.data.airdrops || []);
      setClaimed(claimedRes.data.claims || []);
    } catch (error) {
      console.error('Failed to fetch airdrops:', error);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchAirdrops();
  }, []);

  const handleClaim = async (airdropId: string) => {
    setClaiming(airdropId);
    try {
      await apiClient.post(`/v2/airdrops/${airdropId}/claim`, {});
      await fetchAirdrops();
    } catch (error: any) {
      console.error('Failed to claim airdrop:', error);
      alert(error?.response?.data?.detail || 'Claim failed');
    } finally {
      setClaiming(null);
    }
  };

  const isClaimed = (airdropId: string) => {
    return claimed.some(c => c.airdropId === airdropId);
  };

  return (
    <div className="space-y-6">
      <Card>
        <CardHeader>
          <div className="flex items-center justify-between">
            <CardTitle className="flex items-center gap-2">
              <Gift className="w-5 h-5" />
              {isZh ? '可用空投' : 'Available Airdrops'}
            </CardTitle>
            <Button variant="outline" size="sm" onClick={fetchAirdrops} disabled={loading}>
              <RefreshCw className={`h-4 w-4 mr-2 ${loading ? 'animate-spin' : ''}`} />
              {isZh ? '刷新' : 'Refresh'}
            </Button>
          </div>
        </CardHeader>
        <CardContent>
          <div className="space-y-4">
            {airdrops.map((airdrop) => (
              <div key={airdrop.id} className="border rounded-lg p-4">
                <div className="flex items-start justify-between">
                  <div className="flex-1">
                    <div className="flex items-center gap-2 mb-2">
                      <h3 className="font-semibold">{airdrop.name}</h3>
                      <Badge>{airdrop.symbol}</Badge>
                    </div>
                    <p className="text-sm text-gray-600 mb-3">{airdrop.description}</p>
                    <div className="grid grid-cols-2 gap-2 text-sm">
                      <div>
                        <span className="text-gray-500">{isZh ? '总量' : 'Total'}:</span>
                        <span className="ml-2 font-medium">{airdrop.totalAmount.toLocaleString()}</span>
                      </div>
                      <div>
                        <span className="text-gray-500">{isZh ? '剩余' : 'Remaining'}:</span>
                        <span className="ml-2 font-medium">{airdrop.remainingAmount.toLocaleString()}</span>
                      </div>
                    </div>
                  </div>
                  <div className="ml-4">
                    {isClaimed(airdrop.id) ? (
                      <Button disabled variant="outline" size="sm">
                        <CheckCircle className="h-4 w-4 mr-2" />
                        {isZh ? '已领取' : 'Claimed'}
                      </Button>
                    ) : (
                      <Button
                        onClick={() => handleClaim(airdrop.id)}
                        disabled={claiming === airdrop.id}
                        size="sm"
                      >
                        {claiming === airdrop.id ? (
                          <RefreshCw className="h-4 w-4 mr-2 animate-spin" />
                        ) : (
                          <Gift className="h-4 w-4 mr-2" />
                        )}
                        {isZh ? '领取' : 'Claim'}
                      </Button>
                    )}
                  </div>
                </div>
              </div>
            ))}
            {airdrops.length === 0 && !loading && (
              <div className="text-center py-8 text-gray-500">
                {isZh ? '暂无可用空投' : 'No airdrops available'}
              </div>
            )}
          </div>
        </CardContent>
      </Card>

      {claimed.length > 0 && (
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <CheckCircle className="w-5 h-5" />
              {isZh ? '已领取空投' : 'Claimed Airdrops'}
            </CardTitle>
          </CardHeader>
          <CardContent>
            <div className="space-y-2">
              {claimed.map((claim) => (
                <div key={claim.id} className="flex items-center justify-between p-3 border rounded-lg">
                  <div>
                    <div className="font-medium">{claim.name}</div>
                    <div className="text-sm text-gray-500">
                      {claim.amount} {claim.symbol}
                    </div>
                  </div>
                  <div className="text-right">
                    <Badge variant="outline">{claim.status}</Badge>
                    <div className="text-xs text-gray-500 mt-1">
                      {new Date(claim.claimedAt).toLocaleDateString()}
                    </div>
                  </div>
                </div>
              ))}
            </div>
          </CardContent>
        </Card>
      )}
    </div>
  );
};

export default AirdropsList;
