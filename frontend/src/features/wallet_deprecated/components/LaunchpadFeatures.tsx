import React, { useState } from 'react';
// no wagmi account used here
import { Card, CardContent } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { 
  Clock,
  Star,
  ArrowUpRight,
  BarChart3,
  Shield
} from 'lucide-react';
import { useLanguage } from '@/context/LanguageContext';

interface LaunchpadProject {
  id: string;
  name: string;
  symbol: string;
  description: string;
  status: 'upcoming' | 'live' | 'ended' | 'cancelled';
  startTime: number;
  endTime: number;
  targetRaise: number;
  currentRaise: number;
  participants: number;
  price: number;
  priceChange: number;
  category: string;
  isVerified: boolean;
  isWhitelisted: boolean;
  userAllocation?: number;
  userContribution?: number;
}

const LaunchpadFeatures: React.FC = () => {
  const { isZh } = useLanguage();
  // 简化为只保留“项目”

  // 模拟发射平台项目数据
  const [projects] = useState<LaunchpadProject[]>([
    {
      id: '1',
      name: 'AIZC Token Launch',
      symbol: 'AIZC',
      description: 'AI-powered code generation platform token',
      status: 'live',
      startTime: Date.now() - 3600000, // 1小时前开始
      endTime: Date.now() + 86400000, // 24小时后结束
      targetRaise: 1000000,
      currentRaise: 750000,
      participants: 1250,
      price: 2.5,
      priceChange: 15.2,
      category: 'AI/ML',
      isVerified: true,
      isWhitelisted: true,
      userAllocation: 1000,
      userContribution: 2500,
    },
    {
      id: '2',
      name: 'DeFi Protocol Token',
      symbol: 'DEFI',
      description: 'Decentralized finance protocol governance token',
      status: 'upcoming',
      startTime: Date.now() + 86400000, // 1天后开始
      endTime: Date.now() + 172800000, // 2天后结束
      targetRaise: 2000000,
      currentRaise: 0,
      participants: 0,
      price: 1.0,
      priceChange: 0,
      category: 'DeFi',
      isVerified: true,
      isWhitelisted: false,
    },
    {
      id: '3',
      name: 'NFT Marketplace Token',
      symbol: 'NFTM',
      description: 'NFT marketplace and trading platform token',
      status: 'ended',
      startTime: Date.now() - 172800000, // 2天前开始
      endTime: Date.now() - 86400000, // 1天前结束
      targetRaise: 500000,
      currentRaise: 500000,
      participants: 500,
      price: 2.0,
      priceChange: 25.0,
      category: 'NFT',
      isVerified: true,
      isWhitelisted: true,
      userAllocation: 500,
      userContribution: 1000,
    },
  ]);

  const formatCurrency = (value: number) => {
    return new Intl.NumberFormat('en-US', {
      style: 'currency',
      currency: 'USD',
      minimumFractionDigits: 0,
      maximumFractionDigits: 0,
    }).format(value);
  };

  const formatTime = (timestamp: number) => {
    const now = Date.now();
    const diff = timestamp - now;
    const hours = Math.floor(diff / 3600000);
    const minutes = Math.floor((diff % 3600000) / 60000);

    if (diff > 0) {
      return `${hours}h ${minutes}m`;
    } else {
      return 'Ended';
    }
  };

  const getStatusColor = (status: string) => {
    switch (status) {
      case 'upcoming':
        return 'bg-blue-100 text-blue-800';
      case 'live':
        return 'bg-green-100 text-green-800';
      case 'ended':
        return 'bg-gray-100 text-gray-800';
      case 'cancelled':
        return 'bg-red-100 text-red-800';
      default:
        return 'bg-gray-100 text-gray-800';
    }
  };

  const getStatusText = (status: string) => {
    switch (status) {
      case 'upcoming':
        return isZh ? '即将开始' : 'Upcoming';
      case 'live':
        return isZh ? '进行中' : 'Live';
      case 'ended':
        return isZh ? '已结束' : 'Ended';
      case 'cancelled':
        return isZh ? '已取消' : 'Cancelled';
      default:
        return status;
    }
  };


  return (
    <div className="space-y-6">
      {/* 仅保留项目列表 */}
      <div className="space-y-4">
          {projects.map((project) => (
          <Card key={project.id} className="hover:shadow-lg transition-all duration-300 border border-gray-200 rounded-xl">
            <CardContent className="p-6">
                <div className="flex items-start justify-between mb-4">
                  <div className="flex items-center space-x-3">
                  <div className="w-12 h-12 bg-gradient-to-br from-blue-500 to-purple-600 rounded-xl flex items-center justify-center text-white font-bold text-lg shadow-sm">
                      {project.symbol.charAt(0)}
                    </div>
                    <div>
                      <div className="flex items-center space-x-2">
                      <h3 className="font-semibold text-gray-900">{project.name}</h3>
                        {project.isVerified && (
                          <Shield className="h-4 w-4 text-green-500" />
                        )}
                        {project.isWhitelisted && (
                          <Star className="h-4 w-4 text-yellow-500 fill-current" />
                        )}
                      </div>
                      <p className="text-sm text-gray-600">{project.description}</p>
                      <div className="flex items-center space-x-2 mt-1">
                        <Badge className="bg-gray-100 text-gray-800">
                          {project.category}
                        </Badge>
                        <Badge className={getStatusColor(project.status)}>
                          {getStatusText(project.status)}
                        </Badge>
                      </div>
                    </div>
                  </div>
                  
                  <div className="text-right">
                    <div className="text-lg font-semibold">
                      ${project.price}
                    </div>
                    <div className={`text-sm ${
                      project.priceChange >= 0 ? 'text-green-600' : 'text-red-600'
                    }`}>
                      {project.priceChange >= 0 ? '+' : ''}{project.priceChange.toFixed(1)}%
                    </div>
                  </div>
                </div>

                <div className="grid grid-cols-2 md:grid-cols-4 gap-4 mb-4">
                  <div>
                    <div className="text-sm text-gray-600">
                      {isZh ? '目标募集' : 'Target Raise'}
                    </div>
                    <div className="font-medium">
                      {formatCurrency(project.targetRaise)}
                    </div>
                  </div>
                  <div>
                    <div className="text-sm text-gray-600">
                      {isZh ? '当前募集' : 'Current Raise'}
                    </div>
                    <div className="font-medium">
                      {formatCurrency(project.currentRaise)}
                    </div>
                  </div>
                  <div>
                    <div className="text-sm text-gray-600">
                      {isZh ? '参与者' : 'Participants'}
                    </div>
                    <div className="font-medium">
                      {project.participants.toLocaleString()}
                    </div>
                  </div>
                  <div>
                    <div className="text-sm text-gray-600">
                      {isZh ? '剩余时间' : 'Time Left'}
                    </div>
                    <div className="font-medium">
                      {formatTime(project.endTime)}
                    </div>
                  </div>
                </div>

                {/* 进度条 */}
                <div className="mb-4">
              <div className="flex justify-between text-sm text-gray-600 mb-1">
                    <span>{isZh ? '募集进度' : 'Raise Progress'}</span>
                    <span>
                      {((project.currentRaise / project.targetRaise) * 100).toFixed(1)}%
                    </span>
                  </div>
                  <div className="w-full bg-gray-100 rounded h-2 overflow-hidden">
                    <div
                      className="bg-gradient-to-r from-blue-500 to-purple-600 h-2 rounded transition-all duration-500"
                      style={{
                        width: `${(project.currentRaise / project.targetRaise) * 100}%`
                      }}
                    />
                  </div>
                </div>

                {/* 用户分配信息 */}
                {project.userAllocation && (
                  <div className="bg-blue-50 p-3 rounded-lg mb-4">
                    <div className="flex items-center justify-between">
                      <div>
                        <div className="text-sm font-medium text-blue-900">
                          {isZh ? '您的分配' : 'Your Allocation'}
                        </div>
                        <div className="text-sm text-blue-700">
                          {project.userAllocation} {project.symbol}
                        </div>
                      </div>
                      {project.userContribution && (
                        <div className="text-right">
                          <div className="text-sm font-medium text-blue-900">
                            {isZh ? '已投资' : 'Invested'}
                          </div>
                          <div className="text-sm text-blue-700">
                            {formatCurrency(project.userContribution)}
                          </div>
                        </div>
                      )}
                    </div>
                  </div>
                )}

                {/* 操作按钮 */}
                <div className="flex space-x-2">
                  {project.status === 'live' && (
                    <Button className="flex-1 shadow-sm hover:shadow-md">
                      <ArrowUpRight className="h-4 w-4 mr-2" />
                      {isZh ? '参与' : 'Participate'}
                    </Button>
                  )}
                  {project.status === 'upcoming' && (
                    <Button variant="outline" className="flex-1">
                      <Clock className="h-4 w-4 mr-2" />
                      {isZh ? '提醒我' : 'Remind Me'}
                    </Button>
                  )}
                  <Button variant="outline" className="shadow-sm">
                    <BarChart3 className="h-4 w-4" />
                  </Button>
                </div>
              </CardContent>
            </Card>
          ))}
      </div>
    </div>
  );
};

export default LaunchpadFeatures;
