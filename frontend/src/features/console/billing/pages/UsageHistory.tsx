import { useState } from 'react';
import { motion } from 'framer-motion';
import {
  Search,
  Filter,
  Download,
  Calendar,
  Cpu,
  HardDrive,
  Zap,
  Database,
  ChevronDown,
  ChevronUp,
} from 'lucide-react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { useLanguage } from '@/context/LanguageContext';
import { cn } from '@/lib/utils';

// Animation component
const FadeIn = ({ children, delay = 0 }: { children: React.ReactNode; delay?: number }) => (
  <motion.div
    initial={{ opacity: 0, y: 20 }}
    animate={{ opacity: 1, y: 0 }}
    transition={{ duration: 0.5, delay, ease: [0.25, 0.4, 0.25, 1] }}
  >
    {children}
  </motion.div>
);

// GlassCard component
const GlassCard = ({ children, className = '', hover = true }: { children: React.ReactNode; className?: string; hover?: boolean }) => (
  <div className={cn(
    'relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl',
    hover && 'group hover:border-white/20 transition-all duration-500',
    className
  )}>
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

interface UsageRecord {
  id: string;
  date: string;
  service: string;
  resource: string;
  quantity: number;
  unit: string;
  cost: number;
  status: 'completed' | 'pending' | 'failed';
}

interface UsageHistoryProps {
  records?: UsageRecord[];
}

export function UsageHistory({
  records = [
    { id: '1', date: '2026-03-30', service: 'AI Compute', resource: 'GPU A100', quantity: 24, unit: 'hours', cost: 48.00, status: 'completed' },
    { id: '2', date: '2026-03-29', service: 'Storage', resource: 'SSD Block', quantity: 100, unit: 'GB', cost: 5.00, status: 'completed' },
    { id: '3', date: '2026-03-29', service: 'Bandwidth', resource: 'Egress', quantity: 500, unit: 'GB', cost: 25.00, status: 'completed' },
    { id: '4', date: '2026-03-28', service: 'AI Compute', resource: 'GPU A100', quantity: 12, unit: 'hours', cost: 24.00, status: 'completed' },
    { id: '5', date: '2026-03-28', service: 'Database', resource: 'PostgreSQL', quantity: 720, unit: 'hours', cost: 14.40, status: 'completed' },
    { id: '6', date: '2026-03-27', service: 'AI Compute', resource: 'GPU V100', quantity: 8, unit: 'hours', cost: 12.00, status: 'completed' },
    { id: '7', date: '2026-03-27', service: 'Storage', resource: 'Object Storage', quantity: 250, unit: 'GB', cost: 5.00, status: 'completed' },
    { id: '8', date: '2026-03-26', service: 'AI Compute', resource: 'GPU A100', quantity: 36, unit: 'hours', cost: 72.00, status: 'completed' },
  ],
}: UsageHistoryProps) {
  const { isZh } = useLanguage();
  const [searchQuery, setSearchQuery] = useState('');
  const [selectedService, setSelectedService] = useState<string>('all');
  const [expandedRow, setExpandedRow] = useState<string | null>(null);

  const serviceIcons: Record<string, React.ElementType> = {
    'AI Compute': Cpu,
    'Storage': HardDrive,
    'Bandwidth': Zap,
    'Database': Database,
  };

  const serviceColors: Record<string, string> = {
    'AI Compute': 'from-blue-500 to-cyan-500',
    'Storage': 'from-purple-500 to-pink-500',
    'Bandwidth': 'from-amber-500 to-orange-500',
    'Database': 'from-emerald-500 to-teal-500',
  };

  const filteredRecords = records.filter((record) => {
    const matchesSearch = record.service.toLowerCase().includes(searchQuery.toLowerCase()) ||
                         record.resource.toLowerCase().includes(searchQuery.toLowerCase());
    const matchesService = selectedService === 'all' || record.service === selectedService;
    return matchesSearch && matchesService;
  });

  const totalCost = filteredRecords.reduce((sum, record) => sum + record.cost, 0);

  return (
    <div className="space-y-6">
      {/* Header */}
      <FadeIn>
        <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
          <div>
            <h1 className="text-2xl font-bold text-white">
              {isZh ? '使用历史' : 'Usage History'}
            </h1>
            <p className="text-slate-400 mt-1">
              {isZh ? '查看您的资源使用记录和费用明细' : 'View your resource usage records and cost breakdown'}
            </p>
          </div>
          <Button variant="outline" className="border-slate-700 text-slate-300">
            <Download className="w-4 h-4 mr-2" />
            {isZh ? '导出报告' : 'Export Report'}
          </Button>
        </div>
      </FadeIn>

      {/* Summary Cards */}
      <FadeIn delay={0.1}>
        <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
          {[
            {
              label: isZh ? '总费用' : 'Total Cost',
              value: `$${totalCost.toFixed(2)}`,
              icon: Calendar,
              color: 'from-blue-500 to-cyan-500',
            },
            {
              label: isZh ? '使用记录' : 'Records',
              value: String(filteredRecords.length),
              icon: Database,
              color: 'from-purple-500 to-pink-500',
            },
            {
              label: isZh ? '计算时长' : 'Compute Hours',
              value: String(filteredRecords
                .filter(r => r.service === 'AI Compute')
                .reduce((sum, r) => sum + r.quantity, 0)),
              icon: Cpu,
              color: 'from-amber-500 to-orange-500',
            },
            {
              label: isZh ? '存储使用' : 'Storage Used',
              value: `${filteredRecords
                .filter(r => r.service === 'Storage')
                .reduce((sum, r) => sum + r.quantity, 0)} GB`,
              icon: HardDrive,
              color: 'from-emerald-500 to-teal-500',
            },
          ].map((stat) => (
            <GlassCard key={stat.label} className="p-4">
              <div className="flex items-center gap-3">
                <div className={cn(
                  'w-10 h-10 rounded-lg bg-gradient-to-br flex items-center justify-center',
                  stat.color
                )}>
                  <stat.icon className="w-5 h-5 text-white" />
                </div>
                <div>
                  <p className="text-slate-400 text-sm">{stat.label}</p>
                  <p className="text-white font-semibold text-lg">{stat.value}</p>
                </div>
              </div>
            </GlassCard>
          ))}
        </div>
      </FadeIn>

      {/* Filters */}
      <FadeIn delay={0.2}>
        <GlassCard className="p-4">
          <div className="flex flex-col sm:flex-row gap-4">
            <div className="relative flex-1">
              <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-slate-500" />
              <Input
                placeholder={isZh ? '搜索服务或资源...' : 'Search service or resource...'}
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
                className="pl-10 bg-slate-800/50 border-slate-700 text-white placeholder:text-slate-500"
              />
            </div>
            <Select value={selectedService} onValueChange={setSelectedService}>
              <SelectTrigger className="w-[200px] bg-slate-800/50 border-slate-700 text-white">
                <Filter className="w-4 h-4 mr-2" />
                <SelectValue placeholder={isZh ? '选择服务' : 'Select Service'} />
              </SelectTrigger>
              <SelectContent className="bg-slate-800 border-slate-700">
                <SelectItem value="all">{isZh ? '全部服务' : 'All Services'}</SelectItem>
                <SelectItem value="AI Compute">AI Compute</SelectItem>
                <SelectItem value="Storage">Storage</SelectItem>
                <SelectItem value="Bandwidth">Bandwidth</SelectItem>
                <SelectItem value="Database">Database</SelectItem>
              </SelectContent>
            </Select>
          </div>
        </GlassCard>
      </FadeIn>

      {/* Usage Table */}
      <FadeIn delay={0.3}>
        <GlassCard className="overflow-hidden" hover={false}>
          <Table>
            <TableHeader>
              <TableRow className="border-slate-700/50 hover:bg-transparent">
                <TableHead className="text-slate-400">{isZh ? '日期' : 'Date'}</TableHead>
                <TableHead className="text-slate-400">{isZh ? '服务' : 'Service'}</TableHead>
                <TableHead className="text-slate-400">{isZh ? '资源' : 'Resource'}</TableHead>
                <TableHead className="text-slate-400">{isZh ? '用量' : 'Quantity'}</TableHead>
                <TableHead className="text-slate-400">{isZh ? '费用' : 'Cost'}</TableHead>
                <TableHead className="text-slate-400">{isZh ? '状态' : 'Status'}</TableHead>
                <TableHead className="text-slate-400 w-10"></TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {filteredRecords.map((record) => {
                const Icon = serviceIcons[record.service] || Database;
                const isExpanded = expandedRow === record.id;
                return (
                  <TableRow
                    key={record.id}
                    className="border-slate-700/50 hover:bg-slate-800/50 cursor-pointer"
                    onClick={() => setExpandedRow(isExpanded ? null : record.id)}
                  >
                    <TableCell className="text-slate-300">{record.date}</TableCell>
                    <TableCell>
                      <div className="flex items-center gap-2">
                        <div className={cn(
                          'w-8 h-8 rounded-lg bg-gradient-to-br flex items-center justify-center',
                          serviceColors[record.service] || 'from-slate-500 to-slate-600'
                        )}>
                          <Icon className="w-4 h-4 text-white" />
                        </div>
                        <span className="text-white">{record.service}</span>
                      </div>
                    </TableCell>
                    <TableCell className="text-slate-300">{record.resource}</TableCell>
                    <TableCell className="text-slate-300">
                      {record.quantity} {record.unit}
                    </TableCell>
                    <TableCell className="text-white font-medium">
                      ${record.cost.toFixed(2)}
                    </TableCell>
                    <TableCell>
                      <Badge
                        variant="secondary"
                        className={cn(
                          record.status === 'completed' && 'bg-emerald-500/10 text-emerald-400',
                          record.status === 'pending' && 'bg-amber-500/10 text-amber-400',
                          record.status === 'failed' && 'bg-red-500/10 text-red-400'
                        )}
                      >
                        {record.status === 'completed'
                          ? (isZh ? '已完成' : 'Completed')
                          : record.status === 'pending'
                          ? (isZh ? '处理中' : 'Pending')
                          : (isZh ? '失败' : 'Failed')}
                      </Badge>
                    </TableCell>
                    <TableCell>
                      {isExpanded ? (
                        <ChevronUp className="w-4 h-4 text-slate-500" />
                      ) : (
                        <ChevronDown className="w-4 h-4 text-slate-500" />
                      )}
                    </TableCell>
                  </TableRow>
                );
              })}
            </TableBody>
          </Table>
        </GlassCard>
      </FadeIn>
    </div>
  );
}

export default UsageHistory;
