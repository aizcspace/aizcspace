/**
 * 代币释放时间轴可视化组件
 */

import React from 'react';
import { type VestingInfo } from '@/services/linearVestingService';
import { Progress } from '@/components/ui/progress';
import { Badge } from '@/components/ui/badge';
import { Calendar, Clock, TrendingUp } from 'lucide-react';

interface VestingTimelineProps {
  vesting: VestingInfo;
}

export function VestingTimeline({ vesting }: VestingTimelineProps) {
  const startDate = new Date(vesting.startTime * 1000);
  const endDate = new Date(vesting.fullVestTime * 1000);
  const now = new Date();

  // 计算进度
  const progress = Math.min(100, vesting.vestingPercentage);

  // 里程碑数据
  const milestones = [
    {
      day: 0,
      percentage: 0,
      amount: 0,
      label: '开始',
      date: startDate,
      active: progress >= 0,
    },
    {
      day: 45,
      percentage: 25,
      amount: vesting.totalAmount * 0.25,
      label: '25%',
      date: new Date(startDate.getTime() + 45 * 24 * 60 * 60 * 1000),
      active: progress >= 25,
    },
    {
      day: 90,
      percentage: 50,
      amount: vesting.totalAmount * 0.5,
      label: '50%',
      date: new Date(startDate.getTime() + 90 * 24 * 60 * 60 * 1000),
      active: progress >= 50,
    },
    {
      day: 135,
      percentage: 75,
      amount: vesting.totalAmount * 0.75,
      label: '75%',
      date: new Date(startDate.getTime() + 135 * 24 * 60 * 60 * 1000),
      active: progress >= 75,
    },
    {
      day: 180,
      percentage: 100,
      amount: vesting.totalAmount,
      label: '100%',
      date: endDate,
      active: progress >= 100,
    },
  ];

  return (
    <div className="space-y-6">
      {/* 顶部统计卡片 */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
        <div className="flex items-center gap-3 p-4 bg-muted/50 rounded-lg">
          <Calendar className="h-5 w-5 text-primary" />
          <div>
            <p className="text-sm text-muted-foreground">已过时间</p>
            <p className="text-lg font-semibold">{vesting.daysElapsed} 天</p>
          </div>
        </div>

        <div className="flex items-center gap-3 p-4 bg-muted/50 rounded-lg">
          <Clock className="h-5 w-5 text-orange-600" />
          <div>
            <p className="text-sm text-muted-foreground">剩余时间</p>
            <p className="text-lg font-semibold">{vesting.daysRemaining} 天</p>
          </div>
        </div>

        <div className="flex items-center gap-3 p-4 bg-muted/50 rounded-lg">
          <TrendingUp className="h-5 w-5 text-green-600" />
          <div>
            <p className="text-sm text-muted-foreground">释放进度</p>
            <p className="text-lg font-semibold">{progress.toFixed(1)}%</p>
          </div>
        </div>
      </div>

      {/* 时间范围显示 */}
      <div className="flex justify-between items-center text-sm text-muted-foreground">
        <div>
          <p className="font-medium">开始时间</p>
          <p>{startDate.toLocaleDateString('zh-CN')}</p>
        </div>
        <div className="text-center">
          <Badge variant="outline" className="text-xs">
            {vesting.daysElapsed} / 180 天
          </Badge>
        </div>
        <div className="text-right">
          <p className="font-medium">完全释放</p>
          <p>{endDate.toLocaleDateString('zh-CN')}</p>
        </div>
      </div>

      {/* 进度条 */}
      <div className="relative">
        <Progress value={progress} className="h-3" />
        {/* 当前位置指示器 */}
        {progress < 100 && (
          <div
            className="absolute top-1/2 -translate-y-1/2 w-4 h-4 bg-primary rounded-full border-2 border-background shadow-lg"
            style={{ left: `${progress}%`, transform: 'translate(-50%, -50%)' }}
          />
        )}
      </div>

      {/* 里程碑 */}
      <div className="grid grid-cols-5 gap-2">
        {milestones.map((milestone, index) => (
          <Milestone
            key={index}
            milestone={milestone}
            isActive={milestone.active}
            isCurrent={
              progress >= milestone.percentage &&
              (index === milestones.length - 1 || progress < milestones[index + 1].percentage)
            }
          />
        ))}
      </div>

      {/* 详细信息 */}
      <div className="grid grid-cols-2 gap-4 pt-4 border-t">
        <div>
          <p className="text-sm text-muted-foreground mb-1">总金额</p>
          <p className="text-xl font-bold">{vesting.totalAmount.toLocaleString()}</p>
        </div>

        <div>
          <p className="text-sm text-muted-foreground mb-1">已释放</p>
          <p className="text-xl font-bold text-green-600">
            {vesting.vestedAmount.toLocaleString()}
          </p>
        </div>

        <div>
          <p className="text-sm text-muted-foreground mb-1">已领取</p>
          <p className="text-xl font-bold text-blue-600">
            {vesting.releasedAmount.toLocaleString()}
          </p>
        </div>

        <div>
          <p className="text-sm text-muted-foreground mb-1">可领取</p>
          <p className="text-xl font-bold text-primary">
            {vesting.claimableAmount.toLocaleString()}
          </p>
        </div>
      </div>
    </div>
  );
}

// ================================================================
// 里程碑组件
// ================================================================

interface MilestoneProps {
  milestone: {
    day: number;
    percentage: number;
    amount: number;
    label: string;
    date: Date;
    active: boolean;
  };
  isActive: boolean;
  isCurrent: boolean;
}

function Milestone({ milestone, isActive, isCurrent }: MilestoneProps) {
  return (
    <div className="flex flex-col items-center text-center space-y-2">
      {/* 圆点 */}
      <div
        className={`
          w-3 h-3 rounded-full border-2 transition-all
          ${
            isActive
              ? 'bg-primary border-primary scale-125'
              : 'bg-muted border-muted-foreground/30'
          }
          ${isCurrent ? 'ring-2 ring-primary ring-offset-2' : ''}
        `}
      />

      {/* 标签 */}
      <Badge
        variant={isActive ? 'default' : 'outline'}
        className={`text-xs ${isCurrent ? 'font-bold' : ''}`}
      >
        {milestone.label}
      </Badge>

      {/* 天数 */}
      <p className="text-xs text-muted-foreground">第{milestone.day}天</p>

      {/* 金额 */}
      <p className={`text-xs font-medium ${isActive ? 'text-primary' : 'text-muted-foreground'}`}>
        {milestone.amount.toLocaleString()}
      </p>

      {/* 日期 */}
      <p className="text-xs text-muted-foreground">
        {milestone.date.toLocaleDateString('zh-CN', {
          month: 'short',
          day: 'numeric',
        })}
      </p>
    </div>
  );
}
