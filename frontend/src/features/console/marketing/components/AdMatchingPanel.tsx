import { useState, useEffect } from 'react';
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
  CardDescription,
} from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Progress } from '@/components/ui/progress';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
  DialogFooter,
} from '@/components/ui/dialog';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import { Input } from '@/components/ui/input';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import {
  Megaphone,
  Wallet,
  Gift,
  TrendingUp,
  Users,
  Target,
  Clock,
  CheckCircle,
  DollarSign,
  Eye,
  MousePointer,
  Award,
} from 'lucide-react';
import { cn } from '@/lib/utils';
import {
  generateMockCampaign,
  generateMockAd,
  generateMockUserRewardAccount,
  formatBidType,
  formatCampaignGoal,
  formatCampaignStatus,
  calculateUserReward,
  BidType,
  CampaignGoal,
  CampaignStatus,
  type AdCampaign,
  type Advertisement,
  type UserRewardAccount,
} from '../services/adMatchingContract';

// 类型定义
interface AdvertiserStats {
  totalSpent: number;
  totalImpressions: number;
  totalClicks: number;
  activeCampaigns: number;
}

export function AdMatchingPanel() {
  const [activeTab, setActiveTab] = useState('advertiser');
  const [campaigns, setCampaigns] = useState<AdCampaign[]>([]);
  const [ads, setAds] = useState<Advertisement[]>([]);
  const [userReward, setUserReward] = useState<UserRewardAccount | null>(null);
  const [isCreateCampaignOpen, setIsCreateCampaignOpen] = useState(false);
  const [isCreateAdOpen, setIsCreateAdOpen] = useState(false);
  const [selectedCampaign, setSelectedCampaign] = useState<AdCampaign | null>(null);

  // 模拟数据加载
  useEffect(() => {
    // 加载广告活动
    const mockCampaigns = Array.from({ length: 3 }, generateMockCampaign);
    setCampaigns(mockCampaigns);

    // 加载广告
    const mockAds = mockCampaigns.flatMap((c) => [
      generateMockAd(c.id),
      generateMockAd(c.id),
    ]);
    setAds(mockAds);

    // 加载用户奖励
    setUserReward(generateMockUserRewardAccount());
  }, []);

  // 广告主统计
  const advertiserStats: AdvertiserStats = {
    totalSpent: campaigns.reduce((sum, c) => sum + c.spent, 0),
    totalImpressions: campaigns.reduce((sum, c) => sum + c.impressions, 0),
    totalClicks: campaigns.reduce((sum, c) => sum + c.clicks, 0),
    activeCampaigns: campaigns.filter((c) => c.status === CampaignStatus.ACTIVE).length,
  };

  return (
    <div className="space-y-6 p-6">
      {/* 标题区 */}
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-2xl font-bold text-slate-200 flex items-center gap-2">
            <Megaphone className="w-6 h-6 text-purple-400" />
            广告撮合引擎
          </h2>
          <p className="text-slate-500 mt-1">
            精准广告投放，用户观看广告获得90%收益分成
          </p>
        </div>
        <div className="flex items-center gap-3">
          <Badge variant="outline" className="bg-green-500/10 text-green-400 border-green-500/30">
            <div className="w-2 h-2 rounded-full bg-green-400 mr-2 animate-pulse" />
            系统正常
          </Badge>
        </div>
      </div>

      {/* 收益分配说明 */}
      <Card className="bg-gradient-to-r from-purple-900/20 to-blue-900/20 border-purple-500/20">
        <CardContent className="p-4">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-4">
              <div className="w-12 h-12 rounded-xl bg-purple-500/20 flex items-center justify-center">
                <Gift className="w-6 h-6 text-purple-400" />
              </div>
              <div>
                <h4 className="font-semibold text-slate-200">收益分配机制</h4>
                <p className="text-sm text-slate-500">
                  广告主投放费用 <span className="text-green-400 font-bold">90%</span> 归用户AGENT，
                  <span className="text-blue-400 font-bold">10%</span> 归平台运营
                </p>
              </div>
            </div>
            <div className="flex items-center gap-6 text-sm">
              <div className="text-center">
                <p className="text-2xl font-bold text-green-400">90%</p>
                <p className="text-slate-500">用户收益</p>
              </div>
              <div className="text-slate-600">+</div>
              <div className="text-center">
                <p className="text-2xl font-bold text-blue-400">10%</p>
                <p className="text-slate-500">平台费用</p>
              </div>
            </div>
          </div>
        </CardContent>
      </Card>

      {/* 主内容区 */}
      <Tabs value={activeTab} onValueChange={setActiveTab} className="space-y-4">
        <TabsList className="bg-slate-800/50 p-1">
          <TabsTrigger value="advertiser" className="data-[state=active]:bg-slate-700">
            <Megaphone className="w-4 h-4 mr-2" />
            广告主管理
          </TabsTrigger>
          <TabsTrigger value="user" className="data-[state=active]:bg-slate-700">
            <Gift className="w-4 h-4 mr-2" />
            我的收益
            {userReward && userReward.pendingClaim > 0 && (
              <Badge variant="secondary" className="ml-2 bg-green-500/20 text-green-400 text-xs">
                可领取
              </Badge>
            )}
          </TabsTrigger>
        </TabsList>

        {/* 广告主管理 */}
        <TabsContent value="advertiser" className="space-y-4">
          {/* 统计卡片 */}
          <div className="grid grid-cols-4 gap-4">
            <StatCard
              icon={DollarSign}
              label="总消耗"
              value={`$${advertiserStats.totalSpent.toLocaleString()}`}
              subtext="AIZC/代币"
              gradient="from-purple-900/50 to-blue-900/50"
              borderColor="border-purple-500/30"
              iconColor="text-purple-400"
            />
            <StatCard
              icon={Eye}
              label="总曝光"
              value={advertiserStats.totalImpressions.toLocaleString()}
              subtext="次展示"
              gradient="from-green-900/50 to-emerald-900/50"
              borderColor="border-green-500/30"
              iconColor="text-green-400"
            />
            <StatCard
              icon={MousePointer}
              label="总点击"
              value={advertiserStats.totalClicks.toLocaleString()}
              subtext="次点击"
              gradient="from-blue-900/50 to-cyan-900/50"
              borderColor="border-blue-500/30"
              iconColor="text-blue-400"
            />
            <StatCard
              icon={Target}
              label="活跃活动"
              value={advertiserStats.activeCampaigns.toString()}
              subtext="个进行中"
              gradient="from-amber-900/50 to-orange-900/50"
              borderColor="border-amber-500/30"
              iconColor="text-amber-400"
            />
          </div>

          {/* 广告活动列表 */}
          <Card className="bg-slate-900/50 border-slate-700">
            <CardHeader>
              <div className="flex items-center justify-between">
                <div>
                  <CardTitle className="text-slate-200">广告活动</CardTitle>
                  <CardDescription className="mt-1">
                    管理您的广告投放活动
                  </CardDescription>
                </div>
                <Button onClick={() => setIsCreateCampaignOpen(true)}>
                  <Megaphone className="w-4 h-4 mr-2" />
                  创建活动
                </Button>
              </div>
            </CardHeader>
            <CardContent>
              <Table>
                <TableHeader>
                  <TableRow className="border-slate-700">
                    <TableHead className="text-slate-400">活动名称</TableHead>
                    <TableHead className="text-slate-400">目标</TableHead>
                    <TableHead className="text-slate-400">预算</TableHead>
                    <TableHead className="text-slate-400">消耗</TableHead>
                    <TableHead className="text-slate-400">曝光/点击</TableHead>
                    <TableHead className="text-slate-400">状态</TableHead>
                    <TableHead className="text-slate-400">操作</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {campaigns.map((campaign) => (
                    <TableRow key={campaign.id} className="border-slate-700">
                      <TableCell className="text-slate-300 font-medium">
                        {campaign.name}
                      </TableCell>
                      <TableCell className="text-slate-300">
                        {formatCampaignGoal(campaign.goal)}
                      </TableCell>
                      <TableCell className="text-slate-300">
                        ${campaign.totalBudget.toLocaleString()}
                      </TableCell>
                      <TableCell className="text-slate-300">
                        ${campaign.spent.toLocaleString()}
                        <Progress
                          value={(campaign.spent / campaign.totalBudget) * 100}
                          className="mt-1 h-1"
                        />
                      </TableCell>
                      <TableCell className="text-slate-300">
                        {campaign.impressions.toLocaleString()} / {campaign.clicks.toLocaleString()}
                      </TableCell>
                      <TableCell>
                        <Badge
                          className={cn(
                            campaign.status === CampaignStatus.ACTIVE &&
                              'bg-green-500/20 text-green-400',
                            campaign.status === CampaignStatus.PAUSED &&
                              'bg-yellow-500/20 text-yellow-400',
                            campaign.status === CampaignStatus.COMPLETED &&
                              'bg-slate-500/20 text-slate-400'
                          )}
                        >
                          {formatCampaignStatus(campaign.status)}
                        </Badge>
                      </TableCell>
                      <TableCell>
                        <Button
                          variant="outline"
                          size="sm"
                          onClick={() => {
                            setSelectedCampaign(campaign);
                            setIsCreateAdOpen(true);
                          }}
                        >
                          创建广告
                        </Button>
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </CardContent>
          </Card>

          {/* 广告列表 */}
          <Card className="bg-slate-900/50 border-slate-700">
            <CardHeader>
              <CardTitle className="text-slate-200">广告列表</CardTitle>
              <CardDescription className="mt-1">
                管理您的广告创意和出价
              </CardDescription>
            </CardHeader>
            <CardContent>
              <div className="grid grid-cols-2 gap-4">
                {ads.map((ad) => (
                  <AdCard key={ad.id} ad={ad} />
                ))}
              </div>
            </CardContent>
          </Card>
        </TabsContent>

        {/* 用户收益 */}
        <TabsContent value="user" className="space-y-4">
          {userReward && (
            <>
              {/* 收益总览 */}
              <div className="grid grid-cols-4 gap-4">
                <Card className="bg-gradient-to-br from-green-900/30 to-emerald-900/30 border-green-500/30">
                  <CardContent className="p-4">
                    <div className="flex items-center justify-between">
                      <div>
                        <p className="text-sm text-green-400">累计收益</p>
                        <p className="text-2xl font-bold text-white">
                          ${userReward.totalEarned.toLocaleString()}
                        </p>
                      </div>
                      <Award className="w-8 h-8 text-green-400" />
                    </div>
                  </CardContent>
                </Card>

                <Card className="bg-gradient-to-br from-blue-900/30 to-cyan-900/30 border-blue-500/30">
                  <CardContent className="p-4">
                    <div className="flex items-center justify-between">
                      <div>
                        <p className="text-sm text-blue-400">待领取</p>
                        <p className="text-2xl font-bold text-white">
                          ${userReward.pendingClaim.toLocaleString()}
                        </p>
                      </div>
                      <Wallet className="w-8 h-8 text-blue-400" />
                    </div>
                    {userReward.pendingClaim > 0 && (
                      <Button className="w-full mt-3" size="sm">
                        立即领取
                      </Button>
                    )}
                  </CardContent>
                </Card>

                <Card className="bg-gradient-to-br from-purple-900/30 to-pink-900/30 border-purple-500/30">
                  <CardContent className="p-4">
                    <div className="flex items-center justify-between">
                      <div>
                        <p className="text-sm text-purple-400">广告观看</p>
                        <p className="text-2xl font-bold text-white">
                          {userReward.impressionCount.toLocaleString()}
                        </p>
                      </div>
                      <Eye className="w-8 h-8 text-purple-400" />
                    </div>
                    <p className="text-xs text-slate-500 mt-2">
                      点击: {userReward.clickCount} | 转化: {userReward.conversionCount}
                    </p>
                  </CardContent>
                </Card>

                <Card className="bg-gradient-to-br from-amber-900/30 to-orange-900/30 border-amber-500/30">
                  <CardContent className="p-4">
                    <div className="flex items-center justify-between">
                      <div>
                        <p className="text-sm text-amber-400">已领取</p>
                        <p className="text-2xl font-bold text-white">
                          ${userReward.totalClaimed.toLocaleString()}
                        </p>
                      </div>
                      <CheckCircle className="w-8 h-8 text-amber-400" />
                    </div>
                    <p className="text-xs text-slate-500 mt-2">
                      上次领取:{' '}
                      {new Date(userReward.lastClaimTime * 1000).toLocaleDateString()}
                    </p>
                  </CardContent>
                </Card>
              </div>

              {/* 收益明细 */}
              <Card className="bg-slate-900/50 border-slate-700">
                <CardHeader>
                  <CardTitle className="text-slate-200">收益明细</CardTitle>
                  <CardDescription className="text-slate-500">
                    最近30天的广告收益记录
                  </CardDescription>
                </CardHeader>
                <CardContent>
                  <Table>
                    <TableHeader>
                      <TableRow className="border-slate-700">
                        <TableHead className="text-slate-400">时间</TableHead>
                        <TableHead className="text-slate-400">广告</TableHead>
                        <TableHead className="text-slate-400">类型</TableHead>
                        <TableHead className="text-slate-400 text-right">收益</TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {Array.from({ length: 5 }).map((_, i) => (
                        <TableRow key={i} className="border-slate-700">
                          <TableCell className="text-slate-300">
                            {new Date(Date.now() - i * 86400000).toLocaleDateString()}
                          </TableCell>
                          <TableCell className="text-slate-300">
                            优质品牌广告 #{1001 + i}
                          </TableCell>
                          <TableCell>
                            <Badge variant="outline" className="text-slate-400">
                              {['展示', '点击', '转化'][i % 3]}
                            </Badge>
                          </TableCell>
                          <TableCell className="text-right text-green-400 font-medium">
                            +${(Math.random() * 10 + 1).toFixed(2)}
                          </TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                </CardContent>
              </Card>
            </>
          )}
        </TabsContent>
      </Tabs>

      {/* 创建活动对话框 */}
      <Dialog open={isCreateCampaignOpen} onOpenChange={setIsCreateCampaignOpen}>
        <DialogContent className="bg-slate-900 border-slate-700">
          <DialogHeader>
            <DialogTitle className="text-slate-200">创建广告活动</DialogTitle>
          </DialogHeader>
          <div className="space-y-4 py-4">
            <div className="space-y-2">
              <label className="text-sm text-slate-400">活动名称</label>
              <Input placeholder="输入活动名称" className="bg-slate-800 border-slate-700" />
            </div>
            <div className="space-y-2">
              <label className="text-sm text-slate-400">活动目标</label>
              <Select>
                <SelectTrigger className="bg-slate-800 border-slate-700">
                  <SelectValue placeholder="选择目标" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value={CampaignGoal.BRAND.toString()}>品牌曝光</SelectItem>
                  <SelectItem value={CampaignGoal.TRAFFIC.toString()}>流量获取</SelectItem>
                  <SelectItem value={CampaignGoal.CONVERSION.toString()}>转化效果</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div className="grid grid-cols-2 gap-4">
              <div className="space-y-2">
                <label className="text-sm text-slate-400">总预算 (AIZC)</label>
                <Input
                  type="number"
                  placeholder="10000"
                  className="bg-slate-800 border-slate-700"
                />
              </div>
              <div className="space-y-2">
                <label className="text-sm text-slate-400">日预算 (AIZC)</label>
                <Input
                  type="number"
                  placeholder="1000"
                  className="bg-slate-800 border-slate-700"
                />
              </div>
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setIsCreateCampaignOpen(false)}>
              取消
            </Button>
            <Button onClick={() => setIsCreateCampaignOpen(false)}>创建活动</Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* 创建广告对话框 */}
      <Dialog open={isCreateAdOpen} onOpenChange={setIsCreateAdOpen}>
        <DialogContent className="bg-slate-900 border-slate-700">
          <DialogHeader>
            <DialogTitle className="text-slate-200">创建广告</DialogTitle>
            <CardDescription>
              {selectedCampaign && `为活动 "${selectedCampaign.name}" 创建广告`}
            </CardDescription>
          </DialogHeader>
          <div className="space-y-4 py-4">
            <div className="space-y-2">
              <label className="text-sm text-slate-400">广告标题</label>
              <Input placeholder="输入广告标题" className="bg-slate-800 border-slate-700" />
            </div>
            <div className="space-y-2">
              <label className="text-sm text-slate-400">广告描述</label>
              <Input placeholder="输入广告描述" className="bg-slate-800 border-slate-700" />
            </div>
            <div className="grid grid-cols-2 gap-4">
              <div className="space-y-2">
                <label className="text-sm text-slate-400">出价类型</label>
                <Select>
                  <SelectTrigger className="bg-slate-800 border-slate-700">
                    <SelectValue placeholder="选择类型" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value={BidType.CPM.toString()}>CPM (每千次展示)</SelectItem>
                    <SelectItem value={BidType.CPC.toString()}>CPC (每次点击)</SelectItem>
                    <SelectItem value={BidType.CPA.toString()}>CPA (每次转化)</SelectItem>
                  </SelectContent>
                </Select>
              </div>
              <div className="space-y-2">
                <label className="text-sm text-slate-400">出价价格 (AIZC)</label>
                <Input
                  type="number"
                  placeholder="1.0"
                  className="bg-slate-800 border-slate-700"
                />
              </div>
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setIsCreateAdOpen(false)}>
              取消
            </Button>
            <Button onClick={() => setIsCreateAdOpen(false)}>创建广告</Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
}

// 统计卡片组件
function StatCard({
  icon: Icon,
  label,
  value,
  subtext,
  gradient,
  borderColor,
  iconColor,
}: {
  icon: typeof Megaphone;
  label: string;
  value: string;
  subtext: string;
  gradient: string;
  borderColor: string;
  iconColor: string;
}) {
  return (
    <Card className={cn('bg-gradient-to-br border', gradient, borderColor)}>
      <CardContent className="p-4">
        <div className="flex items-center justify-between">
          <div>
            <p className="text-sm text-slate-400">{label}</p>
            <p className="text-2xl font-bold text-white">{value}</p>
          </div>
          <Icon className={cn('w-8 h-8', iconColor)} />
        </div>
        <p className="text-xs text-slate-500 mt-2">{subtext}</p>
      </CardContent>
    </Card>
  );
}

// 广告卡片组件
function AdCard({ ad }: { ad: Advertisement }) {
  const bidTypeColors = {
    [BidType.CPM]: 'bg-blue-500/20 text-blue-400',
    [BidType.CPC]: 'bg-green-500/20 text-green-400',
    [BidType.CPA]: 'bg-purple-500/20 text-purple-400',
  };

  return (
    <div className="p-4 rounded-lg bg-slate-800/50 border border-slate-700">
      <div className="flex items-start justify-between">
        <div>
          <div className="flex items-center gap-2">
            <h4 className="font-semibold text-slate-200">{ad.title}</h4>
            <Badge className={bidTypeColors[ad.bidType]}>{formatBidType(ad.bidType)}</Badge>
          </div>
          <p className="text-sm text-slate-500 mt-1">{ad.description}</p>
        </div>
        <div className="text-right">
          <p className="text-xl font-bold text-slate-200">${ad.bidPrice}</p>
          <p className="text-xs text-slate-500">出价</p>
        </div>
      </div>
      <div className="mt-4 pt-3 border-t border-slate-700/50 flex items-center justify-between text-sm">
        <span className="text-slate-500">活动ID: {ad.campaignId}</span>
        <Badge
          variant="outline"
          className={
            ad.status === 1 ? 'text-green-400 border-green-500/30' : 'text-slate-400'
          }
        >
          {ad.status === 1 ? '投放中' : '已暂停'}
        </Badge>
      </div>
    </div>
  );
}
