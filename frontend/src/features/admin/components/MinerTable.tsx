import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '../../../components/ui/table';
import { Badge } from '../../../components/ui/badge';
import { Button } from '../../../components/ui/button';
import { useLanguage } from '../../../context/LanguageContext';
import { formatAddress } from '../../../lib/utils';
import { Eye, MoreVertical } from 'lucide-react';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '../../../components/ui/dropdown-menu';

export interface MinerTableData {
  address: string;
  reputation?: {
    score: number;
    completed_tasks: number;
    total_tasks: number;
    failed_tasks: number;
  };
  stake?: {
    staked_amount: string;
    priority_multiplier: number;
  };
  status?: {
    online: boolean;
    latency_ms?: number;
    workload_percent?: number;
  };
  location?: string;
}

interface MinerTableProps {
  miners: MinerTableData[];
  isLoading?: boolean;
  onViewDetails?: (miner: MinerTableData) => void;
  onManage?: (miner: MinerTableData) => void;
}

export function MinerTable({ 
  miners, 
  isLoading = false,
  onViewDetails,
  onManage,
}: MinerTableProps) {
  const { isZh } = useLanguage();

  if (isLoading) {
    return (
      <div className="text-center py-12 text-gray-500">
        {isZh ? '加载中...' : 'Loading...'}
      </div>
    );
  }

  if (miners.length === 0) {
    return (
      <div className="text-center py-12 text-gray-500">
        {isZh ? '暂无矿工数据' : 'No miner data'}
      </div>
    );
  }

  return (
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead>{isZh ? '地址' : 'Address'}</TableHead>
          <TableHead>{isZh ? '信誉分' : 'Reputation'}</TableHead>
          <TableHead>{isZh ? '质押量' : 'Staked'}</TableHead>
          <TableHead>{isZh ? '完成任务' : 'Completed'}</TableHead>
          <TableHead>{isZh ? '在线状态' : 'Status'}</TableHead>
          <TableHead>{isZh ? '位置' : 'Location'}</TableHead>
          <TableHead>{isZh ? '操作' : 'Actions'}</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {miners.map((miner) => (
          <TableRow key={miner.address}>
            <TableCell className="font-mono text-sm">
              {formatAddress(miner.address)}
            </TableCell>
            <TableCell>
              {miner.reputation ? (
                <div className="flex items-center gap-2">
                  <span className="font-medium">{miner.reputation.score}</span>
                  {miner.reputation.score >= 8000 && (
                    <Badge variant="default" className="bg-green-500">
                      {isZh ? '优秀' : 'Excellent'}
                    </Badge>
                  )}
                </div>
              ) : (
                <span className="text-gray-400">-</span>
              )}
            </TableCell>
            <TableCell>
              {miner.stake ? (
                <div>
                  <div className="font-medium">
                    {parseFloat(miner.stake.staked_amount).toLocaleString()} POWER
                  </div>
                  <div className="text-xs text-gray-500">
                    {isZh ? '倍率' : 'Multiplier'}: {(miner.stake.priority_multiplier / 10000).toFixed(2)}x
                  </div>
                </div>
              ) : (
                <span className="text-gray-400">-</span>
              )}
            </TableCell>
            <TableCell>
              {miner.reputation ? (
                <div className="flex items-center gap-2">
                  <span className="text-green-600 font-medium">
                    {miner.reputation.completed_tasks}
                  </span>
                  <span className="text-gray-400">/</span>
                  <span>{miner.reputation.total_tasks}</span>
                  {miner.reputation.failed_tasks > 0 && (
                    <span className="text-red-600 text-xs">
                      ({miner.reputation.failed_tasks} {isZh ? '失败' : 'failed'})
                    </span>
                  )}
                </div>
              ) : (
                <span className="text-gray-400">-</span>
              )}
            </TableCell>
            <TableCell>
              {miner.status ? (
                <div className="space-y-1">
                  <Badge variant={miner.status.online ? 'default' : 'secondary'}>
                    {miner.status.online ? (isZh ? '在线' : 'Online') : (isZh ? '离线' : 'Offline')}
                  </Badge>
                  {miner.status.online && (
                    <div className="text-xs text-gray-500">
                      {miner.status.latency_ms && (
                        <div>{miner.status.latency_ms}ms</div>
                      )}
                      {miner.status.workload_percent !== undefined && (
                        <div>{miner.status.workload_percent}% {isZh ? '负载' : 'load'}</div>
                      )}
                    </div>
                  )}
                </div>
              ) : (
                <span className="text-gray-400">-</span>
              )}
            </TableCell>
            <TableCell>
              {miner.location ? (
                <span className="text-sm">{miner.location}</span>
              ) : (
                <span className="text-gray-400">-</span>
              )}
            </TableCell>
            <TableCell>
              <DropdownMenu>
                <DropdownMenuTrigger asChild>
                  <Button variant="ghost" size="sm">
                    <MoreVertical className="w-4 h-4" />
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end">
                  {onViewDetails && (
                    <DropdownMenuItem onClick={() => onViewDetails(miner)}>
                      <Eye className="w-4 h-4 mr-2" />
                      {isZh ? '查看详情' : 'View Details'}
                    </DropdownMenuItem>
                  )}
                  {onManage && (
                    <DropdownMenuItem onClick={() => onManage(miner)}>
                      {isZh ? '管理' : 'Manage'}
                    </DropdownMenuItem>
                  )}
                </DropdownMenuContent>
              </DropdownMenu>
            </TableCell>
          </TableRow>
        ))}
      </TableBody>
    </Table>
  );
}


