import { useState } from 'react';
import { useLanguage } from '@/context/LanguageContext';
import { useOrders, useUpdateOrderStatus } from '../../hooks/useOrders';
import { useEcommerceStore } from '../../stores';
import type { Order, OrderStatus } from '../../types';
import {
  Search,
  Package,
  Truck,
  CheckCircle,
  XCircle,
  Clock,
  MoreHorizontal,
  Eye,
  RefreshCcw,
  Filter,
  ChevronLeft,
  ChevronRight,
  DollarSign,
  User,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import { Skeleton } from '@/components/ui/skeleton';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';

interface OrderListProps {
  onViewDetail: (order: Order) => void;
}

const statusConfig: Record<
  OrderStatus,
  { label: string; variant: 'default' | 'secondary' | 'destructive' | 'outline'; icon: React.ReactNode }
> = {
  pending: { label: '待付款', variant: 'outline', icon: <Clock className="w-3 h-3" /> },
  paid: { label: '已付款', variant: 'secondary', icon: <DollarSign className="w-3 h-3" /> },
  processing: { label: '处理中', variant: 'secondary', icon: <Package className="w-3 h-3" /> },
  shipped: { label: '已发货', variant: 'default', icon: <Truck className="w-3 h-3" /> },
  delivered: { label: '已送达', variant: 'default', icon: <CheckCircle className="w-3 h-3" /> },
  completed: { label: '已完成', variant: 'default', icon: <CheckCircle className="w-3 h-3" /> },
  cancelled: { label: '已取消', variant: 'destructive', icon: <XCircle className="w-3 h-3" /> },
  refunding: { label: '退款中', variant: 'destructive', icon: <RefreshCcw className="w-3 h-3" /> },
};

export function OrderList({ onViewDetail }: OrderListProps) {
  const { isZh } = useLanguage();
  const { orderFilters, setOrderFilters } = useEcommerceStore();
  const [page, setPage] = useState(1);
  const [statusDialogOpen, setStatusDialogOpen] = useState(false);
  const [selectedOrder, setSelectedOrder] = useState<Order | null>(null);
  const [newStatus, setNewStatus] = useState<OrderStatus | null>(null);

  const { data, isLoading } = useOrders(orderFilters, page, 10);
  const updateOrderStatus = useUpdateOrderStatus();

  const handleSearch = (value: string) => {
    setOrderFilters({ search: value });
    setPage(1);
  };

  const handleStatusFilter = (value: string) => {
    setOrderFilters({ status: value === 'all' ? undefined : (value as OrderStatus) });
    setPage(1);
  };

  const handleStatusChange = (order: Order, status: OrderStatus) => {
    setSelectedOrder(order);
    setNewStatus(status);
    setStatusDialogOpen(true);
  };

  const confirmStatusChange = () => {
    if (selectedOrder && newStatus) {
      updateOrderStatus.mutate({
        id: selectedOrder.id,
        status: newStatus,
      });
      setStatusDialogOpen(false);
      setSelectedOrder(null);
      setNewStatus(null);
    }
  };

  const formatPrice = (price: number) => {
    return new Intl.NumberFormat(isZh ? 'zh-CN' : 'en-US', {
      style: 'currency',
      currency: 'CNY',
    }).format(price);
  };

  const formatDate = (dateString: string) => {
    return new Date(dateString).toLocaleDateString(isZh ? 'zh-CN' : 'en-US');
  };

  return (
    <div className="space-y-4">
      {/* Header */}
      <div>
        <h2 className="text-2xl font-bold text-white">
          {isZh ? '订单管理' : 'Orders'}
        </h2>
        <p className="text-gray-400 text-sm mt-1">
          {isZh ? '管理订单状态和物流信息' : 'Manage order status and logistics'}
        </p>
      </div>

      {/* Filters */}
      <div className="flex items-center gap-4">
        <div className="relative flex-1 max-w-md">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-gray-400" />
          <Input
            placeholder={isZh ? '搜索订单号或客户...' : 'Search order or customer...'}
            value={orderFilters.search || ''}
            onChange={(e) => handleSearch(e.target.value)}
            className="pl-10 bg-slate-800/50 border-white/10 text-white"
          />
        </div>
        <Select
          value={orderFilters.status || 'all'}
          onValueChange={handleStatusFilter}
        >
          <SelectTrigger className="w-40 bg-slate-800/50 border-white/10 text-white">
            <Filter className="w-4 h-4 mr-2" />
            <SelectValue placeholder={isZh ? '状态筛选' : 'Filter by status'} />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="all">{isZh ? '全部状态' : 'All Statuses'}</SelectItem>
            <SelectItem value="pending">{isZh ? '待付款' : 'Pending'}</SelectItem>
            <SelectItem value="paid">{isZh ? '已付款' : 'Paid'}</SelectItem>
            <SelectItem value="processing">{isZh ? '处理中' : 'Processing'}</SelectItem>
            <SelectItem value="shipped">{isZh ? '已发货' : 'Shipped'}</SelectItem>
            <SelectItem value="delivered">{isZh ? '已送达' : 'Delivered'}</SelectItem>
            <SelectItem value="completed">{isZh ? '已完成' : 'Completed'}</SelectItem>
            <SelectItem value="cancelled">{isZh ? '已取消' : 'Cancelled'}</SelectItem>
            <SelectItem value="refunding">{isZh ? '退款中' : 'Refunding'}</SelectItem>
          </SelectContent>
        </Select>
      </div>

      {/* Orders Table */}
      <div className="bg-slate-800/50 rounded-lg border border-white/5 overflow-hidden">
        <Table>
          <TableHeader>
            <TableRow className="border-white/5 hover:bg-transparent">
              <TableHead className="text-gray-400">{isZh ? '订单信息' : 'Order'}</TableHead>
              <TableHead className="text-gray-400">{isZh ? '客户' : 'Customer'}</TableHead>
              <TableHead className="text-gray-400">{isZh ? '金额' : 'Amount'}</TableHead>
              <TableHead className="text-gray-400">{isZh ? '状态' : 'Status'}</TableHead>
              <TableHead className="text-gray-400">{isZh ? '日期' : 'Date'}</TableHead>
              <TableHead className="text-gray-400 text-right">{isZh ? '操作' : 'Actions'}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {isLoading ? (
              Array.from({ length: 5 }).map((_, i) => (
                <TableRow key={i} className="border-white/5">
                  <TableCell><Skeleton className="h-12 w-full" /></TableCell>
                  <TableCell><Skeleton className="h-4 w-24" /></TableCell>
                  <TableCell><Skeleton className="h-4 w-20" /></TableCell>
                  <TableCell><Skeleton className="h-6 w-20" /></TableCell>
                  <TableCell><Skeleton className="h-4 w-24" /></TableCell>
                  <TableCell><Skeleton className="h-8 w-8 ml-auto" /></TableCell>
                </TableRow>
              ))
            ) : data?.orders.length === 0 ? (
              <TableRow>
                <TableCell colSpan={6} className="text-center py-12 text-gray-400">
                  {isZh ? '暂无订单' : 'No orders found'}
                </TableCell>
              </TableRow>
            ) : (
              data?.orders.map((order) => (
                <TableRow key={order.id} className="border-white/5 hover:bg-white/5">
                  <TableCell>
                    <div>
                      <p className="font-medium text-white">{order.orderNo}</p>
                      <p className="text-sm text-gray-400">
                        {order.items.length} {isZh ? '件商品' : 'items'}
                      </p>
                    </div>
                  </TableCell>
                  <TableCell>
                    <div className="flex items-center gap-2">
                      <User className="w-4 h-4 text-gray-400" />
                      <div>
                        <p className="text-white">{order.customer.name}</p>
                        <p className="text-sm text-gray-400">{order.customer.email}</p>
                      </div>
                    </div>
                  </TableCell>
                  <TableCell>
                    <p className="font-medium text-white">{formatPrice(order.amounts.total)}</p>
                  </TableCell>
                  <TableCell>
                    <Badge
                      variant={statusConfig[order.status].variant}
                      className="flex items-center gap-1 w-fit"
                    >
                      {statusConfig[order.status].icon}
                      {statusConfig[order.status].label}
                    </Badge>
                  </TableCell>
                  <TableCell>
                    <p className="text-gray-400">{formatDate(order.createdAt)}</p>
                  </TableCell>
                  <TableCell className="text-right">
                    <DropdownMenu>
                      <DropdownMenuTrigger asChild>
                        <Button variant="ghost" size="icon" className="text-gray-400 hover:text-white">
                          <MoreHorizontal className="w-4 h-4" />
                        </Button>
                      </DropdownMenuTrigger>
                      <DropdownMenuContent align="end" className="bg-slate-800 border-white/10">
                        <DropdownMenuItem
                          onClick={() => onViewDetail(order)}
                          className="text-white hover:bg-white/10 cursor-pointer"
                        >
                          <Eye className="w-4 h-4 mr-2" />
                          {isZh ? '查看详情' : 'View Details'}
                        </DropdownMenuItem>
                        {order.status === 'pending' && (
                          <DropdownMenuItem
                            onClick={() => handleStatusChange(order, 'paid')}
                            className="text-white hover:bg-white/10 cursor-pointer"
                          >
                            <DollarSign className="w-4 h-4 mr-2" />
                            {isZh ? '标记为已付款' : 'Mark as Paid'}
                          </DropdownMenuItem>
                        )}
                        {order.status === 'paid' && (
                          <DropdownMenuItem
                            onClick={() => handleStatusChange(order, 'processing')}
                            className="text-white hover:bg-white/10 cursor-pointer"
                          >
                            <Package className="w-4 h-4 mr-2" />
                            {isZh ? '开始处理' : 'Start Processing'}
                          </DropdownMenuItem>
                        )}
                        {order.status === 'processing' && (
                          <DropdownMenuItem
                            onClick={() => handleStatusChange(order, 'shipped')}
                            className="text-white hover:bg-white/10 cursor-pointer"
                          >
                            <Truck className="w-4 h-4 mr-2" />
                            {isZh ? '标记为已发货' : 'Mark as Shipped'}
                          </DropdownMenuItem>
                        )}
                        {order.status === 'shipped' && (
                          <DropdownMenuItem
                            onClick={() => handleStatusChange(order, 'delivered')}
                            className="text-white hover:bg-white/10 cursor-pointer"
                          >
                            <CheckCircle className="w-4 h-4 mr-2" />
                            {isZh ? '标记为已送达' : 'Mark as Delivered'}
                          </DropdownMenuItem>
                        )}
                      </DropdownMenuContent>
                    </DropdownMenu>
                  </TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>

        {/* Pagination */}
        {data && data.pagination.totalPages > 1 && (
          <div className="flex items-center justify-between px-4 py-4 border-t border-white/5">
            <p className="text-sm text-gray-400">
              {isZh
                ? `显示 ${(page - 1) * 10 + 1} - ${Math.min(page * 10, data.pagination.total)} 条，共 ${data.pagination.total} 条`
                : `Showing ${(page - 1) * 10 + 1} - ${Math.min(page * 10, data.pagination.total)} of ${data.pagination.total}`}
            </p>
            <div className="flex items-center gap-2">
              <Button
                variant="outline"
                size="sm"
                onClick={() => setPage((p) => Math.max(1, p - 1))}
                disabled={page === 1}
                className="border-white/10 text-white hover:bg-white/10"
              >
                <ChevronLeft className="w-4 h-4" />
              </Button>
              <span className="text-sm text-gray-400">
                {page} / {data.pagination.totalPages}
              </span>
              <Button
                variant="outline"
                size="sm"
                onClick={() => setPage((p) => Math.min(data.pagination.totalPages, p + 1))}
                disabled={page === data.pagination.totalPages}
                className="border-white/10 text-white hover:bg-white/10"
              >
                <ChevronRight className="w-4 h-4" />
              </Button>
            </div>
          </div>
        )}
      </div>

      {/* Status Change Confirmation Dialog */}
      <Dialog open={statusDialogOpen} onOpenChange={setStatusDialogOpen}>
        <DialogContent className="bg-slate-800 border-white/10">
          <DialogHeader>
            <DialogTitle className="text-white">
              {isZh ? '确认更改状态' : 'Confirm Status Change'}
            </DialogTitle>
            <DialogDescription className="text-gray-400">
              {isZh
                ? `确定要将订单 "${selectedOrder?.orderNo}" 的状态更改为 "${newStatus ? statusConfig[newStatus].label : ''}" 吗？`
                : `Are you sure you want to change order "${selectedOrder?.orderNo}" status to "${newStatus ? statusConfig[newStatus].label : ''}"?`}
            </DialogDescription>
          </DialogHeader>
          <div className="flex justify-end gap-2 mt-4">
            <Button
              variant="outline"
              onClick={() => setStatusDialogOpen(false)}
              className="border-white/10 text-white hover:bg-white/10"
            >
              {isZh ? '取消' : 'Cancel'}
            </Button>
            <Button
              onClick={confirmStatusChange}
              className="bg-orange-500 hover:bg-orange-600"
            >
              {isZh ? '确认' : 'Confirm'}
            </Button>
          </div>
        </DialogContent>
      </Dialog>
    </div>
  );
}
