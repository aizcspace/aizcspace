import { useQuery } from '@tanstack/react-query'
import { Card, CardHeader, CardTitle, CardContent } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Progress } from '@/components/ui/progress'
import { Button } from '@/components/ui/button'
import { Wallet, TrendingUp, Coins, ArrowRight } from 'lucide-react'
import { useWalletAuth } from '@/hooks/useWalletAuth'

interface TokenAllocation {
  token_symbol: string
  total_tokens: number
  released_tokens: number
  available_to_withdraw: number
  still_locked: number
}

interface Investment {
  investment_id: string
  project_id: string
  project_name: string
  investor_type: 'user' | 'miner'
  invested_token: 'AIT' | 'AIZC'
  invested_amount: number
  token_allocation: TokenAllocation
  invested_at: string
}

export function MyInvestments() {
  const { address } = useWalletAuth()

  const { data, isLoading } = useQuery({
    queryKey: ['user-investments', address],
    queryFn: async () => {
      const res = await fetch(`/api/v1/users/${address}/investments`)
      if (!res.ok) throw new Error('Failed to fetch investments')
      return res.json()
    },
    enabled: !!address,
  })

  if (!address) {
    return (
      <div className="flex items-center justify-center h-96">
        <Card className="p-6 text-center">
          <Wallet className="w-12 h-12 mx-auto text-gray-400 mb-4" />
          <h3 className="text-lg font-semibold mb-2">未连接钱包</h3>
          <p className="text-sm text-gray-600 mb-4">
            请先连接钱包查看您的投资
          </p>
          <Button>连接钱包</Button>
        </Card>
      </div>
    )
  }

  if (isLoading) {
    return (
      <div className="flex items-center justify-center h-96">
        <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600"></div>
      </div>
    )
  }

  const investments: Investment[] = data?.investments || []
  const totalInvestedUSD = data?.total_invested_usd || 0
  const totalTokensAllocated = data?.total_tokens_allocated || 0

  return (
    <div className="container mx-auto px-4 py-8 space-y-6">
      {/* 页面标题 */}
      <div>
        <h1 className="text-3xl font-bold">我的投资</h1>
        <p className="text-gray-600 mt-1">查看和管理您的项目投资</p>
      </div>

      {/* 统计卡片 */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
        <Card>
          <CardContent className="pt-6">
            <div className="flex items-center gap-3">
              <div className="p-3 bg-blue-100 rounded-lg">
                <Wallet className="w-6 h-6 text-blue-600" />
              </div>
              <div>
                <div className="text-sm text-gray-600">总投资价值</div>
                <div className="text-2xl font-bold">${totalInvestedUSD.toFixed(2)}</div>
              </div>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardContent className="pt-6">
            <div className="flex items-center gap-3">
              <div className="p-3 bg-green-100 rounded-lg">
                <Coins className="w-6 h-6 text-green-600" />
              </div>
              <div>
                <div className="text-sm text-gray-600">已获代币</div>
                <div className="text-2xl font-bold">{totalTokensAllocated.toLocaleString()}</div>
              </div>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardContent className="pt-6">
            <div className="flex items-center gap-3">
              <div className="p-3 bg-purple-100 rounded-lg">
                <TrendingUp className="w-6 h-6 text-purple-600" />
              </div>
              <div>
                <div className="text-sm text-gray-600">投资项目</div>
                <div className="text-2xl font-bold">{investments.length}</div>
              </div>
            </div>
          </CardContent>
        </Card>
      </div>

      {/* 投资列表 */}
      <div className="space-y-4">
        <h2 className="text-xl font-semibold">投资详情</h2>

        {investments.length === 0 ? (
          <Card className="p-12">
            <div className="text-center">
              <Coins className="w-16 h-16 mx-auto text-gray-300 mb-4" />
              <h3 className="text-lg font-semibold text-gray-700 mb-2">暂无投资记录</h3>
              <p className="text-sm text-gray-500 mb-6">
                开始投资项目,获取项目代币收益
              </p>
              <Button onClick={() => window.location.href = '/projects'}>
                浏览项目
                <ArrowRight className="w-4 h-4 ml-2" />
              </Button>
            </div>
          </Card>
        ) : (
          investments.map((inv) => (
            <Card key={inv.investment_id} className="hover:shadow-lg transition-shadow">
              <CardContent className="p-6">
                <div className="flex justify-between items-start mb-4">
                  <div>
                    <h3 className="text-lg font-semibold">{inv.project_name}</h3>
                    <div className="flex gap-2 mt-2">
                      <Badge variant={inv.investor_type === 'user' ? 'default' : 'secondary'}>
                        {inv.investor_type === 'user' ? '普通投资' : '矿工投资'}
                      </Badge>
                      <Badge variant="outline">{inv.invested_token}</Badge>
                    </div>
                  </div>
                  <div className="text-right">
                    <div className="text-sm text-gray-600">投资金额</div>
                    <div className="text-xl font-bold">
                      {inv.invested_amount.toLocaleString()} {inv.invested_token}
                    </div>
                    <div className="text-xs text-gray-500 mt-1">
                      {new Date(inv.invested_at).toLocaleDateString('zh-CN')}
                    </div>
                  </div>
                </div>

                {/* 代币归属期进度 */}
                <div className="bg-gray-50 rounded-lg p-4 mb-4">
                  <div className="flex justify-between text-sm mb-2">
                    <span className="text-gray-700">归属期进度</span>
                    <span className="font-medium">
                      {inv.token_allocation.released_tokens.toLocaleString()} /{' '}
                      {inv.token_allocation.total_tokens.toLocaleString()} {inv.token_allocation.token_symbol}
                    </span>
                  </div>
                  <Progress
                    value={
                      (inv.token_allocation.released_tokens / inv.token_allocation.total_tokens) * 100
                    }
                    className="h-2"
                  />
                  <p className="text-xs text-gray-500 mt-2">
                    已解锁:{' '}
                    {((inv.token_allocation.released_tokens / inv.token_allocation.total_tokens) * 100).toFixed(1)}%
                  </p>
                </div>

                {/* 代币余额信息 */}
                <div className="grid grid-cols-4 gap-3">
                  <div className="bg-gray-50 rounded p-3">
                    <div className="text-xs text-gray-600">总分配</div>
                    <div className="font-semibold mt-1">
                      {inv.token_allocation.total_tokens.toLocaleString()}
                    </div>
                  </div>
                  <div className="bg-green-50 rounded p-3">
                    <div className="text-xs text-green-700">已释放</div>
                    <div className="font-semibold text-green-700 mt-1">
                      {inv.token_allocation.released_tokens.toLocaleString()}
                    </div>
                  </div>
                  <div className="bg-blue-50 rounded p-3">
                    <div className="text-xs text-blue-700">可提取</div>
                    <div className="font-semibold text-blue-700 mt-1">
                      {inv.token_allocation.available_to_withdraw.toLocaleString()}
                    </div>
                  </div>
                  <div className="bg-gray-50 rounded p-3">
                    <div className="text-xs text-gray-600">锁定中</div>
                    <div className="font-semibold text-gray-700 mt-1">
                      {inv.token_allocation.still_locked.toLocaleString()}
                    </div>
                  </div>
                </div>

                {/* 提取按钮 */}
                {inv.token_allocation.available_to_withdraw > 0 && (
                  <Button className="w-full mt-4" variant="outline">
                    提取 {inv.token_allocation.available_to_withdraw.toLocaleString()}{' '}
                    {inv.token_allocation.token_symbol}
                  </Button>
                )}
              </CardContent>
            </Card>
          ))
        )}
      </div>
    </div>
  )
}

export default MyInvestments
