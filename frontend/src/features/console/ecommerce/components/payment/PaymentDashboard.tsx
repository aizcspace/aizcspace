import { useState } from 'react';
import { useLanguage } from '@/context/LanguageContext';
import { usePaymentMethods, useInvoices, useUpdatePaymentMethodStatus, useSetDefaultPaymentMethod } from '../../hooks/usePayment';
import type { PaymentMethod, Invoice } from '../../types';
import {
  CreditCard,
  Bitcoin,
  Wallet,
  Globe,
  CheckCircle,
  XCircle,
  Star,
  FileText,
  Download,
  Settings,
  Plus,
  AlertCircle,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Switch } from '@/components/ui/switch';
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

const paymentIcons: Record<string, React.ElementType> = {
  credit_card: CreditCard,
  alipay: Wallet,
  wechat_pay: Wallet,
  crypto: Bitcoin,
  paypal: Globe,
  stripe: CreditCard,
};

const paymentColors: Record<string, string> = {
  credit_card: 'bg-blue-500/20 text-blue-400',
  alipay: 'bg-blue-400/20 text-blue-300',
  wechat_pay: 'bg-green-500/20 text-green-400',
  crypto: 'bg-amber-500/20 text-amber-400',
  paypal: 'bg-indigo-500/20 text-indigo-400',
  stripe: 'bg-purple-500/20 text-purple-400',
};

export function PaymentDashboard() {
  const { isZh } = useLanguage();
  const { data: paymentMethods, isLoading: methodsLoading } = usePaymentMethods();
  const { data: invoices, isLoading: invoicesLoading } = useInvoices();
  const updateStatus = useUpdatePaymentMethodStatus();
  const setDefault = useSetDefaultPaymentMethod();

  const [cryptoDialogOpen, setCryptoDialogOpen] = useState(false);
  const [selectedPayment, setSelectedPayment] = useState<PaymentMethod | null>(null);

  const handleTogglePayment = (method: PaymentMethod) => {
    updateStatus.mutate({ id: method.id, isEnabled: !method.isEnabled });
  };

  const handleSetDefault = (method: PaymentMethod) => {
    if (!method.isDefault) {
      setDefault.mutate(method.id);
    }
  };

  const openCryptoDialog = (method: PaymentMethod) => {
    setSelectedPayment(method);
    setCryptoDialogOpen(true);
  };

  const formatCurrency = (value: number) => {
    return new Intl.NumberFormat(isZh ? 'zh-CN' : 'en-US', {
      style: 'currency',
      currency: 'CNY',
    }).format(value);
  };

  const formatDate = (dateString: string) => {
    return new Date(dateString).toLocaleDateString(isZh ? 'zh-CN' : 'en-US');
  };

  const getInvoiceStatusColor = (status: string) => {
    switch (status) {
      case 'paid':
        return 'bg-green-500/20 text-green-400';
      case 'sent':
        return 'bg-blue-500/20 text-blue-400';
      case 'overdue':
        return 'bg-red-500/20 text-red-400';
      default:
        return 'bg-gray-500/20 text-gray-400';
    }
  };

  const getInvoiceStatusLabel = (status: string) => {
    const labels: Record<string, string> = {
      draft: isZh ? '草稿' : 'Draft',
      sent: isZh ? '已发送' : 'Sent',
      paid: isZh ? '已付款' : 'Paid',
      overdue: isZh ? '已逾期' : 'Overdue',
      cancelled: isZh ? '已取消' : 'Cancelled',
    };
    return labels[status] || status;
  };

  return (
    <div className="space-y-6">
      {/* Header */}
      <div>
        <h2 className="text-2xl font-bold text-white">
          {isZh ? '支付管理' : 'Payment Management'}
        </h2>
        <p className="text-gray-400 text-sm mt-1">
          {isZh ? '配置支付方式和发票管理' : 'Configure payment methods and invoice management'}
        </p>
      </div>

      <Tabs defaultValue="methods" className="w-full">
        <TabsList className="bg-slate-800/50 border border-white/10">
          <TabsTrigger value="methods" className="data-[state=active]:bg-orange-500">
            <CreditCard className="w-4 h-4 mr-2" />
            {isZh ? '支付方式' : 'Payment Methods'}
          </TabsTrigger>
          <TabsTrigger value="crypto" className="data-[state=active]:bg-orange-500">
            <Bitcoin className="w-4 h-4 mr-2" />
            {isZh ? '加密货币' : 'Crypto'}
          </TabsTrigger>
          <TabsTrigger value="invoices" className="data-[state=active]:bg-orange-500">
            <FileText className="w-4 h-4 mr-2" />
            {isZh ? '发票管理' : 'Invoices'}
          </TabsTrigger>
        </TabsList>

        {/* Payment Methods Tab */}
        <TabsContent value="methods" className="space-y-4">
          <div className="grid grid-cols-2 gap-4">
            {methodsLoading
              ? Array.from({ length: 4 }).map((_, i) => (
                  <Skeleton key={i} className="h-40 w-full" />
                ))
              : paymentMethods?.map((method) => {
                  const Icon = paymentIcons[method.type] || CreditCard;
                  const colorClass = paymentColors[method.type] || 'bg-gray-500/20 text-gray-400';

                  return (
                    <Card
                      key={method.id}
                      className={`bg-slate-800/50 border-white/5 ${
                        !method.isEnabled ? 'opacity-60' : ''
                      }`}
                    >
                      <CardContent className="p-6">
                        <div className="flex items-start justify-between">
                          <div className="flex items-center gap-4">
                            <div className={`w-12 h-12 rounded-lg ${colorClass} flex items-center justify-center`}>
                              <Icon className="w-6 h-6" />
                            </div>
                            <div>
                              <div className="flex items-center gap-2">
                                <h3 className="text-lg font-bold text-white">{method.name}</h3>
                                {method.isDefault && (
                                  <Badge className="bg-amber-500/20 text-amber-400">
                                    <Star className="w-3 h-3 mr-1" />
                                    {isZh ? '默认' : 'Default'}
                                  </Badge>
                                )}
                              </div>
                              <p className="text-gray-400 text-sm mt-1">{method.description}</p>
                              <div className="flex items-center gap-2 mt-2">
                                {method.supportedCurrencies.map((currency) => (
                                  <Badge
                                    key={currency}
                                    variant="secondary"
                                    className="bg-slate-700 text-white text-xs"
                                  >
                                    {currency}
                                  </Badge>
                                ))}
                              </div>
                            </div>
                          </div>
                          <div className="flex flex-col items-end gap-2">
                            <Switch
                              checked={method.isEnabled}
                              onCheckedChange={() => handleTogglePayment(method)}
                            />
                            {method.isEnabled && !method.isDefault && (
                              <Button
                                variant="ghost"
                                size="sm"
                                onClick={() => handleSetDefault(method)}
                                className="text-amber-400 hover:text-amber-300"
                              >
                                <Star className="w-4 h-4 mr-1" />
                                {isZh ? '设为默认' : 'Set Default'}
                              </Button>
                            )}
                          </div>
                        </div>
                      </CardContent>
                    </Card>
                  );
                })}
          </div>
        </TabsContent>

        {/* Crypto Tab */}
        <TabsContent value="crypto" className="space-y-4">
          <Card className="bg-slate-800/50 border-white/5">
            <CardHeader>
              <CardTitle className="text-white">{isZh ? '加密货币支付' : 'Cryptocurrency Payments'}</CardTitle>
            </CardHeader>
            <CardContent>
              <div className="grid grid-cols-2 gap-6">
                {/* Supported Currencies */}
                <div className="space-y-4">
                  <h3 className="text-white font-medium">{isZh ? '支持的币种' : 'Supported Currencies'}</h3>
                  <div className="space-y-2">
                    {['BTC', 'ETH', 'USDT', 'USDC'].map((currency) => (
                      <div
                        key={currency}
                        className="flex items-center justify-between p-3 rounded-lg bg-slate-700/30"
                      >
                        <div className="flex items-center gap-3">
                          <div className="w-8 h-8 rounded-full bg-amber-500/20 flex items-center justify-center">
                            <Bitcoin className="w-4 h-4 text-amber-400" />
                          </div>
                          <span className="text-white font-medium">{currency}</span>
                        </div>
                        <Badge className="bg-green-500/20 text-green-400">
                          {isZh ? '已启用' : 'Enabled'}
                        </Badge>
                      </div>
                    ))}
                  </div>
                </div>

                {/* Crypto Settings */}
                <div className="space-y-4">
                  <h3 className="text-white font-medium">{isZh ? '设置' : 'Settings'}</h3>
                  <div className="space-y-3">
                    <div className="flex items-center justify-between p-3 rounded-lg bg-slate-700/30">
                      <span className="text-white">{isZh ? '自动确认' : 'Auto Confirm'}</span>
                      <Switch defaultChecked />
                    </div>
                    <div className="flex items-center justify-between p-3 rounded-lg bg-slate-700/30">
                      <span className="text-white">{isZh ? '确认次数' : 'Confirmations'}</span>
                      <span className="text-gray-400">6 {isZh ? '次' : 'blocks'}</span>
                    </div>
                    <div className="flex items-center justify-between p-3 rounded-lg bg-slate-700/30">
                      <span className="text-white">{isZh ? '支付有效期' : 'Payment Expiry'}</span>
                      <span className="text-gray-400">2 {isZh ? '小时' : 'hours'}</span>
                    </div>
                  </div>
                </div>
              </div>

              {/* Warning */}
              <div className="mt-6 p-4 rounded-lg bg-amber-500/10 border border-amber-500/20">
                <div className="flex items-start gap-3">
                  <AlertCircle className="w-5 h-5 text-amber-400 mt-0.5" />
                  <div>
                    <p className="text-amber-400 font-medium">{isZh ? '注意事项' : 'Important Notice'}</p>
                    <p className="text-gray-400 text-sm mt-1">
                      {isZh
                        ? '加密货币支付一旦确认后无法退款。请确保客户了解相关风险。'
                        : 'Cryptocurrency payments cannot be refunded once confirmed. Ensure customers understand the risks.'}
                    </p>
                  </div>
                </div>
              </div>
            </CardContent>
          </Card>
        </TabsContent>

        {/* Invoices Tab */}
        <TabsContent value="invoices" className="space-y-4">
          <div className="flex justify-end">
            <Button className="bg-gradient-to-r from-orange-500 to-amber-500 hover:opacity-90">
              <Plus className="w-4 h-4 mr-2" />
              {isZh ? '创建发票' : 'Create Invoice'}
            </Button>
          </div>

          <div className="bg-slate-800/50 rounded-lg border border-white/5 overflow-hidden">
            <Table>
              <TableHeader>
                <TableRow className="border-white/5 hover:bg-transparent">
                  <TableHead className="text-gray-400">{isZh ? '发票号' : 'Invoice #'}</TableHead>
                  <TableHead className="text-gray-400">{isZh ? '客户' : 'Customer'}</TableHead>
                  <TableHead className="text-gray-400">{isZh ? '金额' : 'Amount'}</TableHead>
                  <TableHead className="text-gray-400">{isZh ? '状态' : 'Status'}</TableHead>
                  <TableHead className="text-gray-400">{isZh ? '到期日' : 'Due Date'}</TableHead>
                  <TableHead className="text-gray-400 text-right">{isZh ? '操作' : 'Actions'}</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {invoicesLoading ? (
                  Array.from({ length: 3 }).map((_, i) => (
                    <TableRow key={i} className="border-white/5">
                      <TableCell><Skeleton className="h-4 w-24" /></TableCell>
                      <TableCell><Skeleton className="h-4 w-32" /></TableCell>
                      <TableCell><Skeleton className="h-4 w-20" /></TableCell>
                      <TableCell><Skeleton className="h-6 w-20" /></TableCell>
                      <TableCell><Skeleton className="h-4 w-24" /></TableCell>
                      <TableCell><Skeleton className="h-8 w-20 ml-auto" /></TableCell>
                    </TableRow>
                  ))
                ) : invoices?.length === 0 ? (
                  <TableRow>
                    <TableCell colSpan={6} className="text-center py-12 text-gray-400">
                      {isZh ? '暂无发票' : 'No invoices found'}
                    </TableCell>
                  </TableRow>
                ) : (
                  invoices?.map((invoice) => (
                    <TableRow key={invoice.id} className="border-white/5 hover:bg-white/5">
                      <TableCell>
                        <p className="font-medium text-white">{invoice.invoiceNo}</p>
                      </TableCell>
                      <TableCell>
                        <p className="text-white">{invoice.customer.name}</p>
                        <p className="text-sm text-gray-400">{invoice.customer.email}</p>
                      </TableCell>
                      <TableCell>
                        <p className="font-medium text-white">
                          {formatCurrency(invoice.amounts.total)}
                        </p>
                      </TableCell>
                      <TableCell>
                        <Badge className={getInvoiceStatusColor(invoice.status)}>
                          {getInvoiceStatusLabel(invoice.status)}
                        </Badge>
                      </TableCell>
                      <TableCell>
                        <p className="text-gray-400">{formatDate(invoice.dueDate)}</p>
                      </TableCell>
                      <TableCell className="text-right">
                        <Button
                          variant="ghost"
                          size="sm"
                          className="text-gray-400 hover:text-white"
                        >
                          <Download className="w-4 h-4 mr-2" />
                          {isZh ? '下载' : 'Download'}
                        </Button>
                      </TableCell>
                    </TableRow>
                  ))
                )}
              </TableBody>
            </Table>
          </div>
        </TabsContent>
      </Tabs>
    </div>
  );
}
