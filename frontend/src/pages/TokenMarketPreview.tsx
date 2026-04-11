import { Link } from 'react-router-dom';
import { TrendingUp, BarChart3, DollarSign, Activity, ArrowRight, Lock } from 'lucide-react';
import { Card, CardContent } from '../components/ui/card';
import { Button } from '../components/ui/button';
import { Badge } from '../components/ui/badge';
import { useLanguage } from '../context/LanguageContext';

export function TokenMarketPreview() {
  const { isZh } = useLanguage();

  const marketData = [
    {
      symbol: 'AIZC/USDT',
      price: '$0.25',
      change: '+12.5%',
      volume: '$2.5M',
      high24h: '$0.28',
      low24h: '$0.22',
      color: 'from-blue-500 to-cyan-500',
    },
    {
      symbol: 'PROJ/USDT',
      price: '$1.20',
      change: '+8.3%',
      volume: '$1.8M',
      high24h: '$1.35',
      low24h: '$1.10',
      color: 'from-green-500 to-emerald-500',
    },
    {
      symbol: 'EQUITY/USDT',
      price: '$5.50',
      change: '+15.2%',
      volume: '$3.2M',
      high24h: '$6.20',
      low24h: '$4.80',
      color: 'from-orange-500 to-red-500',
    },
  ];

  const tradingPairs = [
    { pair: 'AIZC/USDT', price: '$0.25', change: '+12.5%', volume: '$2.5M' },
    { pair: 'AIZC/BTC', price: '0.0000042', change: '+8.7%', volume: '$1.2M' },
    { pair: 'AIZC/ETH', price: '0.000065', change: '+15.3%', volume: '$980K' },
    { pair: 'PROJ/AIZC', price: '4.8 AIZC', change: '+6.2%', volume: '$750K' },
    { pair: 'PROJ/USDT', price: '$1.20', change: '+8.3%', volume: '$1.8M' },
    { pair: 'EQUITY/AIZC', price: '22 AIZC', change: '+18.5%', volume: '$1.5M' },
  ];

  return (
    <div className="min-h-screen bg-gradient-to-br from-slate-50 via-blue-50 to-cyan-100 py-16">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        {/* Header */}
        <div className="text-center mb-12">
          <div className="inline-flex items-center gap-3 px-6 py-3 bg-gradient-to-r from-blue-100 to-cyan-100 text-blue-700 rounded-full text-sm font-semibold mb-8 shadow-lg">
            <TrendingUp className="w-5 h-5" />
            {isZh ? '代币市场预览' : 'Token Market Preview'}
          </div>
          <h1 className="text-4xl md:text-6xl font-bold mb-6 bg-gradient-to-r from-slate-900 via-blue-900 to-cyan-900 bg-clip-text text-transparent">
            {isZh ? '代币市场' : 'Token Market'}
          </h1>
          <p className="text-xl text-slate-600 max-w-4xl mx-auto mb-8">
            {isZh ? '实时交易代币，参与流动性奖励，获得交易收益' : 'Trade tokens in real-time, participate in liquidity rewards, earn trading profits'}
          </p>
        </div>

        {/* Market Overview */}
        <div className="grid grid-cols-1 md:grid-cols-4 gap-6 mb-12">
          <Card className="bg-white/80 backdrop-blur-sm border-0 shadow-xl">
            <CardContent className="p-6 text-center">
              <div className="w-12 h-12 bg-gradient-to-r from-blue-500 to-cyan-500 rounded-xl flex items-center justify-center mx-auto mb-4">
                <DollarSign className="w-6 h-6 text-white" />
              </div>
              <div className="text-3xl font-bold text-slate-900 mb-2">$7.5M</div>
              <div className="text-sm text-slate-600">{isZh ? '24小时交易量' : '24h Volume'}</div>
            </CardContent>
          </Card>
          <Card className="bg-white/80 backdrop-blur-sm border-0 shadow-xl">
            <CardContent className="p-6 text-center">
              <div className="w-12 h-12 bg-gradient-to-r from-green-500 to-emerald-500 rounded-xl flex items-center justify-center mx-auto mb-4">
                <TrendingUp className="w-6 h-6 text-white" />
              </div>
              <div className="text-3xl font-bold text-slate-900 mb-2">+12.3%</div>
              <div className="text-sm text-slate-600">{isZh ? '24小时涨幅' : '24h Change'}</div>
            </CardContent>
          </Card>
          <Card className="bg-white/80 backdrop-blur-sm border-0 shadow-xl">
            <CardContent className="p-6 text-center">
              <div className="w-12 h-12 bg-gradient-to-r from-purple-500 to-pink-500 rounded-xl flex items-center justify-center mx-auto mb-4">
                <Activity className="w-6 h-6 text-white" />
              </div>
              <div className="text-3xl font-bold text-slate-900 mb-2">156</div>
              <div className="text-sm text-slate-600">{isZh ? '活跃交易对' : 'Active Pairs'}</div>
            </CardContent>
          </Card>
          <Card className="bg-white/80 backdrop-blur-sm border-0 shadow-xl">
            <CardContent className="p-6 text-center">
              <div className="w-12 h-12 bg-gradient-to-r from-orange-500 to-red-500 rounded-xl flex items-center justify-center mx-auto mb-4">
                <BarChart3 className="w-6 h-6 text-white" />
              </div>
              <div className="text-3xl font-bold text-slate-900 mb-2">$920M</div>
              <div className="text-sm text-slate-600">{isZh ? '总市值' : 'Total Market Cap'}</div>
            </CardContent>
          </Card>
        </div>

        {/* Top Tokens */}
        <div className="mb-12">
          <h2 className="text-3xl font-bold text-center mb-8 text-slate-900">
            {isZh ? '热门代币' : 'Top Tokens'}
          </h2>
          <div className="grid grid-cols-1 md:grid-cols-3 gap-8">
            {marketData.map((token, index) => (
              <Card key={index} className="group hover:shadow-2xl transition-all duration-500 border-0 shadow-lg hover:-translate-y-2 bg-white/80 backdrop-blur-sm">
                <CardContent className="p-6">
                  <div className="flex items-center justify-between mb-4">
                    <div className="flex items-center gap-3">
                      <div className={`w-12 h-12 bg-gradient-to-r ${token.color} rounded-xl flex items-center justify-center`}>
                        <TrendingUp className="w-6 h-6 text-white" />
                      </div>
                      <div>
                        <h3 className="text-lg font-bold text-slate-900">{token.symbol}</h3>
                        <p className="text-sm text-slate-600">{isZh ? '交易对' : 'Trading Pair'}</p>
                      </div>
                    </div>
                    <Badge variant="secondary" className="bg-green-100 text-green-700">
                      {token.change}
                    </Badge>
                  </div>
                  <div className="space-y-3">
                    <div className="flex items-center justify-between">
                      <span className="text-slate-600">{isZh ? '价格' : 'Price'}</span>
                      <span className="text-2xl font-bold text-slate-900">{token.price}</span>
                    </div>
                    <div className="flex items-center justify-between">
                      <span className="text-slate-600">{isZh ? '24h交易量' : '24h Volume'}</span>
                      <span className="text-lg font-semibold text-slate-900">{token.volume}</span>
                    </div>
                    <div className="flex items-center justify-between">
                      <span className="text-slate-600">{isZh ? '24h最高' : '24h High'}</span>
                      <span className="text-sm font-semibold text-slate-900">{token.high24h}</span>
                    </div>
                    <div className="flex items-center justify-between">
                      <span className="text-slate-600">{isZh ? '24h最低' : '24h Low'}</span>
                      <span className="text-sm font-semibold text-slate-900">{token.low24h}</span>
                    </div>
                  </div>
                </CardContent>
              </Card>
            ))}
          </div>
        </div>

        {/* Trading Pairs */}
        <div className="mb-12">
          <h2 className="text-3xl font-bold text-center mb-8 text-slate-900">
            {isZh ? '交易对列表' : 'Trading Pairs'}
          </h2>
          <Card className="bg-white/80 backdrop-blur-sm border-0 shadow-xl">
            <CardContent className="p-0">
              <div className="overflow-x-auto">
                <table className="w-full">
                  <thead className="bg-slate-50">
                    <tr>
                      <th className="px-6 py-4 text-left text-sm font-semibold text-slate-900">{isZh ? '交易对' : 'Pair'}</th>
                      <th className="px-6 py-4 text-right text-sm font-semibold text-slate-900">{isZh ? '价格' : 'Price'}</th>
                      <th className="px-6 py-4 text-right text-sm font-semibold text-slate-900">{isZh ? '24h涨跌' : '24h Change'}</th>
                      <th className="px-6 py-4 text-right text-sm font-semibold text-slate-900">{isZh ? '24h交易量' : '24h Volume'}</th>
                      <th className="px-6 py-4 text-center text-sm font-semibold text-slate-900">{isZh ? '操作' : 'Action'}</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-slate-200">
                    {tradingPairs.map((pair, index) => (
                      <tr key={index} className="hover:bg-slate-50">
                        <td className="px-6 py-4 text-sm font-semibold text-slate-900">{pair.pair}</td>
                        <td className="px-6 py-4 text-sm text-slate-900 text-right">{pair.price}</td>
                        <td className="px-6 py-4 text-sm text-green-600 text-right">{pair.change}</td>
                        <td className="px-6 py-4 text-sm text-slate-900 text-right">{pair.volume}</td>
                        <td className="px-6 py-4 text-center">
                          <Button size="sm" variant="outline" disabled>
                            <Lock className="w-4 h-4 mr-2" />
                            {isZh ? '登录交易' : 'Login to Trade'}
                          </Button>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </CardContent>
          </Card>
        </div>

        {/* CTA */}
        <div className="text-center">
          <Card className="bg-gradient-to-r from-blue-600 to-cyan-600 border-0 shadow-xl">
            <CardContent className="p-8">
              <h3 className="text-2xl font-bold text-white mb-4">
                {isZh ? '开始交易代币' : 'Start Trading Tokens'}
              </h3>
              <p className="text-blue-100 mb-6">
                {isZh ? '登录后即可访问完整的代币交易功能' : 'Access full token trading features after login'}
              </p>
              <Link to="/auth/login">
                <Button size="lg" variant="secondary" className="bg-white text-blue-600 hover:bg-gray-100">
                  {isZh ? '立即登录' : 'Login Now'}
                  <ArrowRight className="w-4 h-4 ml-2" />
                </Button>
              </Link>
            </CardContent>
          </Card>
        </div>
      </div>
    </div>
  );
}
