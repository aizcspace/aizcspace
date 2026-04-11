/**
 * 订单管理页面
 */

import { useState, useEffect } from 'react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { ShoppingBag } from 'lucide-react';
import { listOrders, type SkillOrder } from '../adapters/skillApi';

const statusColors: Record<string, string> = {
  pending: 'bg-yellow-100 text-yellow-800',
  paid: 'bg-green-100 text-green-800',
  failed: 'bg-red-100 text-red-800',
  refunded: 'bg-gray-100 text-gray-800',
  cancelled: 'bg-gray-100 text-gray-800',
};

const statusLabels: Record<string, string> = {
  pending: '待支付',
  paid: '已支付',
  failed: '失败',
  refunded: '已退款',
  cancelled: '已取消',
};

export function MyOrders() {
  const [orders, setOrders] = useState<SkillOrder[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    loadOrders();
  }, []);

  const loadOrders = async () => {
    setLoading(true);
    try {
      const data = await listOrders({ limit: 50 });
      setOrders(data);
    } catch (error) {
      console.error('加载订单失败:', error);
      setOrders([]); // 设置为空数组，显示空状态
    } finally {
      setLoading(false);
    }
  };

  if (loading) {
    return (
      <div className="flex items-center justify-center h-96">
        <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-primary" />
      </div>
    );
  }

  if (orders.length === 0) {
    return (
      <Card>
        <CardContent className="flex flex-col items-center justify-center py-12">
          <ShoppingBag className="w-16 h-16 text-muted-foreground mb-4" />
          <h3 className="text-lg font-medium mb-2">没有订单记录</h3>
          <p className="text-muted-foreground">购买 Skill 后订单会显示在这里</p>
        </CardContent>
      </Card>
    );
  }

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-bold">订单</h2>
        <p className="text-muted-foreground">查看和管理您的订单</p>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>所有订单 ({orders.length})</CardTitle>
        </CardHeader>
        <CardContent>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>订单号</TableHead>
                <TableHead>Skill 名称</TableHead>
                <TableHead>计划</TableHead>
                <TableHead>金额</TableHead>
                <TableHead>状态</TableHead>
                <TableHead>创建时间</TableHead>
                <TableHead>操作</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {orders.map((order) => (
                <TableRow key={order.orderId}>
                  <TableCell className="font-mono text-sm">
                    {order.orderId.substring(0, 16)}...
                  </TableCell>
                  <TableCell>{order.skillName}</TableCell>
                  <TableCell>{order.planName}</TableCell>
                  <TableCell>
                    {order.amountR2R} R2R
                  </TableCell>
                  <TableCell>
                    <Badge className={statusColors[order.status]}>
                      {statusLabels[order.status]}
                    </Badge>
                  </TableCell>
                  <TableCell>
                    {new Date(order.createdAt).toLocaleDateString()}
                  </TableCell>
                  <TableCell>
                    {order.status === 'pending' && (
                      <Button size="sm">支付</Button>
                    )}
                    {order.status === 'paid' && (
                      <Button size="sm" variant="outline">
                        查看详情
                      </Button>
                    )}
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </CardContent>
      </Card>
    </div>
  );
}
