import { useState } from 'react'
import { Card, CardHeader, CardTitle, CardContent } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Badge } from '@/components/ui/badge'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { useWallet } from '@/hooks/useWallet'
import { CheckCircle, Info, TrendingUp } from 'lucide-react'
import { useTokenPrice, useInvestmentValue, useCurrencyFormatter } from '@/hooks/useExchangeRate'
import { Skeleton } from '@/components/ui/skeleton'

interface UserInvestmentFormProps {
  projectId: string
  projectName: string
  tokenSymbol: string
  currentRound: {
    name: string
    price_ait: number
    vesting_months: number
    min_ait: number
    max_ait: number
    discount_percent: number
  }
}

type InvestToken = 'AIT' | 'AIZC'

export function UserInvestmentForm({
  projectId,
  projectName,
  tokenSymbol,
  currentRound,
}: UserInvestmentFormProps) {
  const { address, signAndSubmitTransaction } = useWallet()
  const [investToken, setInvestToken] = useState<InvestToken>('AIT')
  const [amount, setAmount] = useState('')
  const [isLoading, setIsLoading] = useState(false)
  const [error, setError] = useState('')
  const [success, setSuccess] = useState(false)

  // Real-time exchange rates
  const { data: aitPrice, isLoading: aitLoading } = useTokenPrice('AIT')
  const { data: aizcPrice, isLoading: aizcLoading } = useTokenPrice('AIZC')
  const { usdValue, tokenPrice } = useInvestmentValue(parseFloat(amount || '0'), investToken)
  const { formatUSD, formatToken } = useCurrencyFormatter()

  const estimatedTokens = parseFloat(amount || '0') / currentRound.price_ait
  const currentTokenPrice = investToken === 'AIT' ? aitPrice?.price_usd : aizcPrice?.price_usd
  const investedUSD = usdValue

  const isPriceLoading = aitLoading || aizcLoading

  const handleInvest = async () => {
    try {
      setIsLoading(true)
      setError('')

      if (!address) {
        setError('请先连接钱包')
        return
      }

      if (!amount || parseFloat(amount) <= 0) {
        setError('请输入有效的投资金额')
        return
      }

      // 1. 调用智能合约
      const contractFunction = investToken === 'AIT'
        ? 'user_invest_ait'
        : 'user_invest_aizc'

      const tx = await signAndSubmitTransaction({
        type: 'entry_function_payload',
        function: `${import.meta.env.VITE_CONTRACT_ADDRESS}::project_investment::${contractFunction}`,
        type_arguments: [],
        arguments: [
          projectId,
          Math.floor(parseFloat(amount) * 1e8), // 转换为最小单位
        ],
      } as any)

      // 2. 调用后端 API
      const response = await fetch(`/api/v1/projects/${projectId}/invest/user`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          user_address: address,
          invest_token: investToken,
          amount: parseFloat(amount),
          signature: tx.hash,
        }),
      })

      if (!response.ok) {
        const errorData = await response.json()
        throw new Error(errorData.error || '投资失败')
      }

      const result = await response.json()
      setSuccess(true)

      // 显示成功消息
      setTimeout(() => {
        window.location.href = '/my-investments'
      }, 2000)
    } catch (err: any) {
      setError(err.message || '投资失败,请重试')
    } finally {
      setIsLoading(false)
    }
  }

  if (success) {
    return (
      <Card className="border-green-200 bg-green-50">
        <CardContent className="pt-6">
          <div className="flex flex-col items-center gap-4">
            <CheckCircle className="w-16 h-16 text-green-600" />
            <div className="text-center">
              <h3 className="text-xl font-bold text-green-900">投资成功!</h3>
              <p className="text-sm text-green-700 mt-2">
                您将获得 {estimatedTokens.toFixed(0)} {tokenSymbol}
              </p>
              <p className="text-xs text-green-600 mt-1">
                代币将在 {currentRound.vesting_months} 个月内线性释放
              </p>
            </div>
            <Button
              onClick={() => window.location.href = '/my-investments'}
              className="mt-4"
            >
              查看我的投资
            </Button>
          </div>
        </CardContent>
      </Card>
    )
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle className="flex items-center gap-2">
          投资 {projectName}
          <Badge variant="outline">{currentRound.name} 轮</Badge>
        </CardTitle>
      </CardHeader>
      <CardContent className="space-y-4">
        {/* 投资代币选择 */}
        <div>
          <Label htmlFor="investToken">投资代币</Label>
          <div className="flex gap-2 mt-2">
            <button
              onClick={() => setInvestToken('AIT')}
              className={`flex-1 p-3 rounded border-2 transition-all ${
                investToken === 'AIT'
                  ? 'border-blue-500 bg-blue-50'
                  : 'border-gray-200 hover:border-gray-300'
              }`}
            >
              <div className="font-semibold">AIT Token</div>
              {isPriceLoading ? (
                <Skeleton className="h-4 w-24 mt-1" />
              ) : (
                <div className="text-xs text-gray-600 flex items-center gap-1">
                  {formatUSD(aitPrice?.price_usd || 0)}
                  <TrendingUp className="w-3 h-3 text-green-500" />
                </div>
              )}
            </button>
            <button
              onClick={() => setInvestToken('AIZC')}
              className={`flex-1 p-3 rounded border-2 transition-all ${
                investToken === 'AIZC'
                  ? 'border-blue-500 bg-blue-50'
                  : 'border-gray-200 hover:border-gray-300'
              }`}
            >
              <div className="font-semibold">AIZC Token</div>
              {isPriceLoading ? (
                <Skeleton className="h-4 w-24 mt-1" />
              ) : (
                <div className="text-xs text-gray-600 flex items-center gap-1">
                  {formatUSD(aizcPrice?.price_usd || 0)}
                  <TrendingUp className="w-3 h-3 text-green-500" />
                </div>
              )}
            </button>
          </div>
          <p className="text-xs text-gray-500 mt-2 flex items-center gap-1">
            <Info className="w-3 h-3" />
            实时汇率 • 每 30 秒更新
          </p>
        </div>

        {/* 投资金额 */}
        <div>
          <Label htmlFor="amount">投资金额</Label>
          <div className="relative mt-2">
            <Input
              id="amount"
              type="number"
              value={amount}
              onChange={(e) => setAmount(e.target.value)}
              placeholder="输入投资金额"
              className="pr-16"
            />
            <span className="absolute right-3 top-1/2 -translate-y-1/2 text-sm text-gray-500">
              {investToken}
            </span>
          </div>
          <p className="text-xs text-gray-500 mt-1">
            融资范围: {currentRound.min_ait.toLocaleString()} - {currentRound.max_ait.toLocaleString()} AIT
          </p>
        </div>

        {/* 投资信息预览 */}
        <div className="bg-gradient-to-br from-blue-50 to-indigo-50 p-4 rounded-lg border border-blue-200">
          <h4 className="font-semibold mb-3 text-blue-900">投资详情</h4>
          <div className="space-y-2 text-sm">
            <div className="flex justify-between">
              <span className="text-gray-700">当前轮次:</span>
              <div className="flex items-center gap-2">
                <span className="font-medium">{currentRound.name}</span>
                {currentRound.discount_percent > 0 && (
                  <Badge variant="destructive" className="text-xs">
                    {currentRound.discount_percent}% 折扣
                  </Badge>
                )}
              </div>
            </div>
            <div className="flex justify-between">
              <span className="text-gray-700">代币价格:</span>
              <span className="font-medium">
                1 {investToken} = {(1/currentRound.price_ait).toFixed(2)} {tokenSymbol}
              </span>
            </div>
            <div className="flex justify-between">
              <span className="text-gray-700">投资金额 (USD):</span>
              {isPriceLoading ? (
                <Skeleton className="h-5 w-20" />
              ) : (
                <span className="font-medium">{formatUSD(investedUSD)}</span>
              )}
            </div>
            <div className="h-px bg-blue-200 my-2"></div>
            <div className="flex justify-between items-center">
              <span className="text-gray-700">预计获得:</span>
              <span className="font-bold text-lg text-blue-900">
                {estimatedTokens.toFixed(0)} {tokenSymbol}
              </span>
            </div>
            <div className="flex justify-between">
              <span className="text-gray-700">归属期:</span>
              <span className="font-medium">{currentRound.vesting_months} 个月线性释放</span>
            </div>
          </div>
        </div>

        {/* 错误提示 */}
        {error && (
          <Alert variant="destructive">
            <AlertDescription>{error}</AlertDescription>
          </Alert>
        )}

        {/* 投资按钮 */}
        <Button
          onClick={handleInvest}
          className="w-full h-12"
          disabled={!amount || parseFloat(amount) <= 0 || isLoading}
        >
          {isLoading ? '处理中...' : `确认投资 ${amount || '0'} ${investToken}`}
        </Button>

        {/* 用户提示 */}
        <Alert>
          <Info className="h-4 w-4" />
          <AlertDescription className="text-xs">
            <strong>普通用户投资说明:</strong>
            <ul className="list-disc list-inside mt-1 space-y-1">
              <li>您将获得项目代币,但不提供 AI 配额</li>
              <li>代币在归属期内线性释放</li>
              <li>如需提供 AI 配额,请使用"矿工投资"功能</li>
            </ul>
          </AlertDescription>
        </Alert>
      </CardContent>
    </Card>
  )
}
