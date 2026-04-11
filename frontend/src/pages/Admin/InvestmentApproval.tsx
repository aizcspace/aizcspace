import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Card, CardHeader, CardTitle, CardContent } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { Alert, AlertDescription } from '@/components/ui/alert'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { CheckCircle, XCircle, Eye, AlertCircle, Clock, Wallet } from 'lucide-react'

interface TokenAllocation {
  token_symbol: string
  total_tokens: number
  vesting_months: number
  cliff_months: number
}

interface PendingInvestment {
  investment_id: string
  investor_address: string
  investor_type: 'user' | 'miner'
  project_id: string
  project_name: string
  invested_token: 'AIT' | 'AIZC'
  invested_amount: number
  invested_usd: number
  funding_round: string
  token_allocation: TokenAllocation
  invested_at: string
  tx_hash: string
  // 矿工专属信息
  miner_models?: string[]
  miner_endpoint?: string
  available_quota_ait?: number
  overdraft_amount?: number
}

interface ReviewAction {
  investment_id: string
  action: 'approve' | 'reject'
  reason?: string
}

export function InvestmentApproval() {
  const queryClient = useQueryClient()
  const [selectedInvestment, setSelectedInvestment] = useState<PendingInvestment | null>(null)
  const [reviewAction, setReviewAction] = useState<'approve' | 'reject' | null>(null)
  const [reason, setReason] = useState('')
  const [filter, setFilter] = useState<'all' | 'user' | 'miner'>('all')

  // 获取待审核投资列表
  const { data, isLoading, error } = useQuery({
    queryKey: ['pending-investments', filter],
    queryFn: async () => {
      const params = new URLSearchParams()
      if (filter !== 'all') {
        params.append('investor_type', filter)
      }
      const response = await fetch(`/api/v1/admin/investments/pending?${params}`, {
        headers: {
          'Authorization': `Bearer ${localStorage.getItem('adminToken')}`,
        },
      })
      if (!response.ok) throw new Error('Failed to fetch pending investments')
      return response.json()
    },
    refetchInterval: 10000, // 每 10 秒自动刷新
  })

  // 审核投资
  const reviewMutation = useMutation({
    mutationFn: async (action: ReviewAction) => {
      const endpoint = action.action === 'approve' ? 'approve' : 'reject'
      const response = await fetch(`/api/v1/admin/investments/${action.investment_id}/${endpoint}`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${localStorage.getItem('adminToken')}`,
        },
        body: JSON.stringify({ reason: action.reason }),
      })
      if (!response.ok) {
        const errorData = await response.json()
        throw new Error(errorData.error || `Failed to ${action.action} investment`)
      }
      return response.json()
    },
    onSuccess: (_, variables) => {
      queryClient.invalidateQueries({ queryKey: ['pending-investments'] })
      setSelectedInvestment(null)
      setReviewAction(null)
      setReason('')
      const actionText = variables.action === 'approve' ? '批准' : '拒绝'
      alert(`投资${actionText}成功!`)
    },
    onError: (error: Error) => {
      alert(error.message)
    },
  })

  const handleReview = (action: 'approve' | 'reject') => {
    if (!selectedInvestment) return
    setReviewAction(action)
  }

  const confirmReview = () => {
    if (!selectedInvestment || !reviewAction) return
    reviewMutation.mutate({
      investment_id: selectedInvestment.investment_id,
      action: reviewAction,
      reason: reason || undefined,
    })
  }

  const pendingInvestments: PendingInvestment[] = data?.investments || []
  const totalPendingUSD = data?.total_pending_usd || 0
  const totalPendingCount = pendingInvestments.length

  if (isLoading) {
    return (
      <div className="flex items-center justify-center h-96">
        <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600"></div>
      </div>
    )
  }

  if (error) {
    return (
      <div className="container mx-auto px-4 py-8">
        <Alert variant="destructive">
          <AlertCircle className="h-4 w-4" />
          <AlertDescription>
            加载失败: {error instanceof Error ? error.message : '未知错误'}
          </AlertDescription>
        </Alert>
      </div>
    )
  }

  return (
    <div className="container mx-auto px-4 py-8 space-y-6">
      {/* 页面标题 */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-3xl font-bold">投资审核</h1>
          <p className="text-gray-600 mt-1">审核和管理待处理的投资申请</p>
        </div>

        {/* 筛选按钮 */}
        <div className="flex gap-2">
          <Button
            variant={filter === 'all' ? 'default' : 'outline'}
            onClick={() => setFilter('all')}
          >
            全部
          </Button>
          <Button
            variant={filter === 'user' ? 'default' : 'outline'}
            onClick={() => setFilter('user')}
          >
            普通用户
          </Button>
          <Button
            variant={filter === 'miner' ? 'default' : 'outline'}
            onClick={() => setFilter('miner')}
          >
            矿工投资
          </Button>
        </div>
      </div>

      {/* 统计卡片 */}
      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
        <Card>
          <CardContent className="pt-6">
            <div className="flex items-center gap-3">
              <div className="p-3 bg-orange-100 rounded-lg">
                <Clock className="w-6 h-6 text-orange-600" />
              </div>
              <div>
                <div className="text-sm text-gray-600">待审核数量</div>
                <div className="text-2xl font-bold">{totalPendingCount}</div>
              </div>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardContent className="pt-6">
            <div className="flex items-center gap-3">
              <div className="p-3 bg-blue-100 rounded-lg">
                <Wallet className="w-6 h-6 text-blue-600" />
              </div>
              <div>
                <div className="text-sm text-gray-600">待审核总额 (USD)</div>
                <div className="text-2xl font-bold">${totalPendingUSD.toFixed(2)}</div>
              </div>
            </div>
          </CardContent>
        </Card>
      </div>

      {/* 投资列表 */}
      <div className="space-y-4">
        <h2 className="text-xl font-semibold">待审核列表</h2>

        {pendingInvestments.length === 0 ? (
          <Card className="p-12">
            <div className="text-center">
              <CheckCircle className="w-16 h-16 mx-auto text-green-300 mb-4" />
              <h3 className="text-lg font-semibold text-gray-700 mb-2">暂无待审核投资</h3>
              <p className="text-sm text-gray-500">所有投资申请已处理完毕</p>
            </div>
          </Card>
        ) : (
          pendingInvestments.map((investment) => (
            <Card key={investment.investment_id} className="hover:shadow-lg transition-shadow">
              <CardContent className="p-6">
                <div className="flex justify-between items-start">
                  <div className="flex-1">
                    {/* 投资基本信息 */}
                    <div className="flex items-center gap-3 mb-3">
                      <h3 className="text-lg font-semibold">{investment.project_name}</h3>
                      <Badge variant={investment.investor_type === 'user' ? 'default' : 'secondary'}>
                        {investment.investor_type === 'user' ? '普通投资' : '矿工投资'}
                      </Badge>
                      <Badge variant="outline">{investment.funding_round}</Badge>
                    </div>

                    {/* 投资者信息 */}
                    <div className="grid grid-cols-2 gap-4 mb-4">
                      <div>
                        <div className="text-xs text-gray-600">投资者地址</div>
                        <div className="font-mono text-sm">
                          {investment.investor_address.slice(0, 10)}...{investment.investor_address.slice(-8)}
                        </div>
                      </div>
                      <div>
                        <div className="text-xs text-gray-600">投资时间</div>
                        <div className="text-sm">
                          {new Date(investment.invested_at).toLocaleString('zh-CN')}
                        </div>
                      </div>
                    </div>

                    {/* 投资金额 */}
                    <div className="grid grid-cols-3 gap-4 mb-4">
                      <div className="bg-blue-50 rounded p-3">
                        <div className="text-xs text-blue-700">投资代币</div>
                        <div className="font-semibold text-blue-900 mt-1">
                          {investment.invested_amount.toLocaleString()} {investment.invested_token}
                        </div>
                      </div>
                      <div className="bg-green-50 rounded p-3">
                        <div className="text-xs text-green-700">投资价值 (USD)</div>
                        <div className="font-semibold text-green-900 mt-1">
                          ${investment.invested_usd.toFixed(2)}
                        </div>
                      </div>
                      <div className="bg-purple-50 rounded p-3">
                        <div className="text-xs text-purple-700">获得代币</div>
                        <div className="font-semibold text-purple-900 mt-1">
                          {investment.token_allocation.total_tokens.toLocaleString()}{' '}
                          {investment.token_allocation.token_symbol}
                        </div>
                      </div>
                    </div>

                    {/* 矿工专属信息 */}
                    {investment.investor_type === 'miner' && (
                      <div className="bg-gradient-to-r from-indigo-50 to-purple-50 rounded-lg p-4 border border-indigo-200">
                        <h4 className="font-semibold text-indigo-900 mb-2">矿工 API 信息</h4>
                        <div className="grid grid-cols-2 gap-3 text-sm">
                          <div>
                            <span className="text-gray-700">支持模型:</span>
                            <div className="flex flex-wrap gap-1 mt-1">
                              {investment.miner_models?.map((model, idx) => (
                                <Badge key={idx} variant="outline" className="text-xs">
                                  {model}
                                </Badge>
                              ))}
                            </div>
                          </div>
                          <div>
                            <span className="text-gray-700">API Endpoint:</span>
                            <div className="font-mono text-xs mt-1 text-indigo-900">
                              {investment.miner_endpoint}
                            </div>
                          </div>
                          <div>
                            <span className="text-gray-700">可用配额:</span>
                            <div className="font-semibold mt-1">
                              {investment.available_quota_ait?.toLocaleString()} AIT
                            </div>
                          </div>
                          {investment.overdraft_amount && investment.overdraft_amount > 0 && (
                            <div>
                              <span className="text-orange-700">透支金额:</span>
                              <div className="font-semibold text-orange-900 mt-1">
                                {investment.overdraft_amount.toLocaleString()} AIT
                              </div>
                            </div>
                          )}
                        </div>
                      </div>
                    )}

                    {/* 归属期信息 */}
                    <div className="mt-4 text-xs text-gray-600">
                      归属期: {investment.token_allocation.vesting_months} 个月
                      {investment.token_allocation.cliff_months > 0 &&
                        ` (悬崖期 ${investment.token_allocation.cliff_months} 个月)`}
                    </div>

                    {/* 交易哈希 */}
                    <div className="mt-2 text-xs text-gray-500">
                      交易哈希: <span className="font-mono">{investment.tx_hash}</span>
                    </div>
                  </div>

                  {/* 操作按钮 */}
                  <div className="flex flex-col gap-2 ml-4">
                    <Button
                      onClick={() => setSelectedInvestment(investment)}
                      variant="outline"
                      size="sm"
                    >
                      <Eye className="w-4 h-4 mr-2" />
                      详情
                    </Button>
                    <Button
                      onClick={() => {
                        setSelectedInvestment(investment)
                        handleReview('approve')
                      }}
                      variant="default"
                      size="sm"
                      className="bg-green-600 hover:bg-green-700"
                    >
                      <CheckCircle className="w-4 h-4 mr-2" />
                      批准
                    </Button>
                    <Button
                      onClick={() => {
                        setSelectedInvestment(investment)
                        handleReview('reject')
                      }}
                      variant="destructive"
                      size="sm"
                    >
                      <XCircle className="w-4 h-4 mr-2" />
                      拒绝
                    </Button>
                  </div>
                </div>
              </CardContent>
            </Card>
          ))
        )}
      </div>

      {/* 审核确认对话框 */}
      <Dialog open={!!reviewAction} onOpenChange={() => setReviewAction(null)}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>
              {reviewAction === 'approve' ? '确认批准投资' : '确认拒绝投资'}
            </DialogTitle>
            <DialogDescription>
              {reviewAction === 'approve'
                ? '批准后,投资将立即生效,代币归属期开始计算。'
                : '拒绝后,投资将被取消,资金将退回投资者。'}
            </DialogDescription>
          </DialogHeader>

          {selectedInvestment && (
            <div className="space-y-4">
              <div className="bg-gray-50 rounded p-4">
                <div className="grid grid-cols-2 gap-2 text-sm">
                  <div>
                    <span className="text-gray-600">项目:</span>
                    <div className="font-semibold">{selectedInvestment.project_name}</div>
                  </div>
                  <div>
                    <span className="text-gray-600">投资金额:</span>
                    <div className="font-semibold">
                      {selectedInvestment.invested_amount.toLocaleString()}{' '}
                      {selectedInvestment.invested_token}
                    </div>
                  </div>
                  <div>
                    <span className="text-gray-600">投资者类型:</span>
                    <div className="font-semibold">
                      {selectedInvestment.investor_type === 'user' ? '普通用户' : '矿工'}
                    </div>
                  </div>
                  <div>
                    <span className="text-gray-600">获得代币:</span>
                    <div className="font-semibold">
                      {selectedInvestment.token_allocation.total_tokens.toLocaleString()}{' '}
                      {selectedInvestment.token_allocation.token_symbol}
                    </div>
                  </div>
                </div>
              </div>

              {reviewAction === 'reject' && (
                <div>
                  <Label htmlFor="reason">拒绝原因 (可选)</Label>
                  <Textarea
                    id="reason"
                    rows={3}
                    value={reason}
                    onChange={(e) => setReason(e.target.value)}
                    placeholder="请输入拒绝原因..."
                    className="mt-2"
                  />
                </div>
              )}
            </div>
          )}

          <DialogFooter>
            <Button variant="outline" onClick={() => setReviewAction(null)}>
              取消
            </Button>
            <Button
              onClick={confirmReview}
              disabled={reviewMutation.isPending}
              variant={reviewAction === 'approve' ? 'default' : 'destructive'}
            >
              {reviewMutation.isPending ? '处理中...' : reviewAction === 'approve' ? '确认批准' : '确认拒绝'}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}

export default InvestmentApproval
