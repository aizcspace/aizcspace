import { Card, CardContent, CardHeader, CardTitle } from '../../../components/ui/card';
import { useLanguage } from '../../../context/LanguageContext';
import { MapPin, Wifi, WifiOff } from 'lucide-react';
import { Badge } from '../../../components/ui/badge';
import { formatAddress } from '../../../lib/utils';
import { useState } from 'react';

interface MinerLocation {
  address: string;
  lat: number;
  lng: number;
  online: boolean;
  reputation?: number;
  staked?: number;
}

interface MinerMapProps {
  miners: MinerLocation[];
  onMinerClick?: (miner: MinerLocation) => void;
}

export function MinerMap({ miners, onMinerClick }: MinerMapProps) {
  const { isZh } = useLanguage();
  const [selectedMiner, setSelectedMiner] = useState<MinerLocation | null>(null);

  // 如果没有地图库，使用简单的列表视图
  // TODO: 集成Leaflet或Mapbox实现真正的地图
  const handleMinerClick = (miner: MinerLocation) => {
    setSelectedMiner(miner);
    if (onMinerClick) {
      onMinerClick(miner);
    }
  };

  // 按地理位置分组
  const groupedByRegion = miners.reduce((acc, miner) => {
    const region = `${miner.lat.toFixed(1)}, ${miner.lng.toFixed(1)}`;
    if (!acc[region]) {
      acc[region] = [];
    }
    acc[region].push(miner);
    return acc;
  }, {} as Record<string, MinerLocation[]>);

  return (
    <Card>
      <CardHeader>
        <CardTitle className="flex items-center gap-2">
          <MapPin className="w-5 h-5" />
          {isZh ? '矿工分布地图' : 'Miner Distribution Map'}
        </CardTitle>
      </CardHeader>
      <CardContent>
        <div className="mb-4 flex items-center gap-4 text-sm">
          <div className="flex items-center gap-2">
            <div className="w-3 h-3 rounded-full bg-green-500" />
            <span>{isZh ? '在线' : 'Online'}</span>
          </div>
          <div className="flex items-center gap-2">
            <div className="w-3 h-3 rounded-full bg-gray-400" />
            <span>{isZh ? '离线' : 'Offline'}</span>
          </div>
          <div className="text-gray-600">
            {isZh ? '总计' : 'Total'}: {miners.length} |{' '}
            {isZh ? '在线' : 'Online'}: {miners.filter(m => m.online).length}
          </div>
        </div>

        {/* 地图占位符 */}
        <div className="h-96 bg-gray-100 rounded-lg border-2 border-dashed border-gray-300 flex items-center justify-center mb-4">
          <div className="text-center text-gray-500">
            <MapPin className="w-12 h-12 mx-auto mb-2" />
            <div className="text-sm">
              {isZh 
                ? '地图功能需要集成Leaflet或Mapbox库'
                : 'Map feature requires Leaflet or Mapbox integration'
              }
            </div>
            <div className="text-xs mt-1">
              {isZh 
                ? '当前显示列表视图'
                : 'Currently showing list view'
              }
            </div>
          </div>
        </div>

        {/* 矿工列表（作为地图的替代） */}
        <div className="space-y-2 max-h-64 overflow-y-auto">
          {Object.entries(groupedByRegion).map(([region, regionMiners]) => (
            <div key={region} className="border rounded-lg p-3">
              <div className="text-xs font-medium text-gray-600 mb-2">
                {isZh ? '区域' : 'Region'}: {region}
              </div>
              <div className="space-y-1">
                {regionMiners.map((miner) => (
                  <div
                    key={miner.address}
                    className={`flex items-center justify-between p-2 rounded cursor-pointer hover:bg-gray-50 ${
                      selectedMiner?.address === miner.address ? 'bg-blue-50 border border-blue-200' : ''
                    }`}
                    onClick={() => handleMinerClick(miner)}
                  >
                    <div className="flex items-center gap-2">
                      {miner.online ? (
                        <Wifi className="w-4 h-4 text-green-500" />
                      ) : (
                        <WifiOff className="w-4 h-4 text-gray-400" />
                      )}
                      <span className="font-mono text-xs">{formatAddress(miner.address)}</span>
                    </div>
                    <div className="flex items-center gap-2">
                      {miner.reputation && (
                        <Badge variant="outline" className="text-xs">
                          {isZh ? '信誉' : 'Rep'}: {miner.reputation}
                        </Badge>
                      )}
                      {miner.staked && (
                        <Badge variant="outline" className="text-xs">
                          {miner.staked.toLocaleString()} POWER
                        </Badge>
                      )}
                    </div>
                  </div>
                ))}
              </div>
            </div>
          ))}
        </div>

        {selectedMiner && (
          <div className="mt-4 p-3 bg-blue-50 rounded-lg border border-blue-200">
            <div className="text-sm font-medium mb-2">
              {isZh ? '选中矿工' : 'Selected Miner'}
            </div>
            <div className="text-xs space-y-1">
              <div>
                {isZh ? '地址' : 'Address'}: {formatAddress(selectedMiner.address)}
              </div>
              <div>
                {isZh ? '位置' : 'Location'}: {selectedMiner.lat.toFixed(4)}, {selectedMiner.lng.toFixed(4)}
              </div>
              <div>
                {isZh ? '状态' : 'Status'}:{' '}
                <Badge variant={selectedMiner.online ? 'default' : 'secondary'}>
                  {selectedMiner.online ? (isZh ? '在线' : 'Online') : (isZh ? '离线' : 'Offline')}
                </Badge>
              </div>
            </div>
          </div>
        )}
      </CardContent>
    </Card>
  );
}


