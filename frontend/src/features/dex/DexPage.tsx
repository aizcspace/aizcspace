/**
 * DexPage - DEX 交易页面
 * 参考 Vertex Protocol + Uniswap Interface
 */

import React, { useState, useEffect } from "react";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "@/services/api";
import { useLanguage } from "@/context/LanguageContext";
import { useToast } from "@/hooks/use-toast";
import { Skeleton } from "@/components/ui/skeleton";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Badge } from "@/components/ui/badge";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Separator } from "@/components/ui/separator";
import { ArrowUpDown, TrendingUp, TrendingDown, Activity, Clock, BarChart3, Wallet, RefreshCw, Loader2 } from "lucide-react";

const API_BASE = "/api/v1/dex";

function t(isZh, zh, en) { return isZh ? zh : en; }

export function DexPage() {
  const { isZh } = useLanguage();
  const [activeTab, setActiveTab] = useState("spot");
  const [tradingPair, setTradingPair] = useState("AIZC/USDT");
  const [orderType, setOrderType] = useState<"limit" | "market">("market");
  const [side, setSide] = useState<"buy" | "sell">("buy");
  const [price, setPrice] = useState("");
  const [amount, setAmount] = useState("");

  const { data: ticker, isLoading: tickerLoading } = useQuery({
    queryKey: ["dex-ticker", tradingPair],
    queryFn: async () => { const res = await apiClient.get(API_BASE + "/ticker/" + tradingPair); return res.data; },
    refetchInterval: 5000,
  });

  const { data: orderBook, isLoading: obLoading } = useQuery({
    queryKey: ["dex-orderbook", tradingPair],
    queryFn: async () => { const res = await apiClient.get(API_BASE + "/orderbook/" + tradingPair); return res.data; },
    refetchInterval: 2000,
  });

  const { data: trades, isLoading: tradesLoading } = useQuery({
    queryKey: ["dex-trades", tradingPair],
    queryFn: async () => { const res = await apiClient.get(API_BASE + "/trades/" + tradingPair); return res.data; },
    refetchInterval: 3000,
  });

  const { data: balance } = useQuery({
    queryKey: ["dex-balance"],
    queryFn: async () => { const res = await apiClient.get(API_BASE + "/balance"); return res.data; },
  });

  const placeOrderMutation = useMutation({
    mutationFn: async (data: { pair: string; side: string; type: string; price?: number; amount: number }) =>
      apiClient.post(API_BASE + "/orders", data),
    onSuccess: () => {
      useToast().toast({ title: t(isZh, "订单已提交", "Order submitted") });
      useQueryClient().invalidateQueries({ queryKey: ["dex-orderbook"] });
    },
    onError: () => useToast().toast({ title: t(isZh, "下单失败", "Order failed"), variant: "destructive" }),
  });

  const handleSubmitOrder = () => {
    if (!amount) return;
    placeOrderMutation.mutate({
      pair: tradingPair,
      side,
      type: orderType,
      price: orderType === "limit" ? parseFloat(price) : undefined,
      amount: parseFloat(amount),
    });
  };

  const formatPrice = (p) => parseFloat(p || "0").toFixed(4);
  const formatAmount = (a) => parseFloat(a || "0").toFixed(4);
  const total = parseFloat(price || "0") * parseFloat(amount || "0");

  return (
    <div className="container mx-auto py-6 space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-3xl font-bold flex items-center gap-2">
            <BarChart3 className="h-8 w-8" />
            {t(isZh, "DEX 交易", "DEX Trading")}
          </h1>
          <p className="text-muted-foreground mt-2">
            {t(isZh, "专业级去中心化交易体验", "Professional decentralized trading")}
          </p>
        </div>
        <div className="flex gap-2">
          <Select value={tradingPair} onValueChange={setTradingPair}>
            <SelectTrigger className="w-40"><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem value="AIZC/USDT">AIZC/USDT</SelectItem>
              <SelectItem value="ETH/USDT">ETH/USDT</SelectItem>
              <SelectItem value="BTC/USDT">BTC/USDT</SelectItem>
            </SelectContent>
          </Select>
        </div>
      </div>

      {tickerLoading ? <Skeleton className="h-32" /> : ticker && (
        <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
          <Card><CardHeader className="pb-2"><CardTitle className="text-sm font-medium">{t(isZh, "当前价格", "Price")}</CardTitle></CardHeader><CardContent><p className="text-2xl font-bold">{formatPrice(ticker.price)}</p><p className={"text-sm " + (ticker.change >= 0 ? "text-green-500" : "text-red-500") + " flex items-center gap-1"}>{ticker.change >= 0 ? <TrendingUp className="h-4 w-4" /> : <TrendingDown className="h-4 w-4" />}{formatPrice(ticker.change_pct)}%</p></CardContent></Card>
          <Card><CardHeader className="pb-2"><CardTitle className="text-sm font-medium">{t(isZh, "24h 高价", "24h High")}</CardTitle></CardHeader><CardContent><p className="text-2xl font-bold">{formatPrice(ticker.high)}</p></CardContent></Card>
          <Card><CardHeader className="pb-2"><CardTitle className="text-sm font-medium">{t(isZh, "24h 低价", "24h Low")}</CardTitle></CardHeader><CardContent><p className="text-2xl font-bold">{formatPrice(ticker.low)}</p></CardContent></Card>
          <Card><CardHeader className="pb-2"><CardTitle className="text-sm font-medium">{t(isZh, "24h 成交量", "24h Volume")}</CardTitle></CardHeader><CardContent><p className="text-2xl font-bold">{parseFloat(ticker.volume || "0").toLocaleString()}</p></CardContent></Card>
        </div>
      )}

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* Trading Panel */}
        <Card className="lg:col-span-2">
          <CardHeader><CardTitle>{t(isZh, "交易", "Trade")}</CardTitle></CardHeader>
          <CardContent>
            <Tabs value={activeTab} onValueChange={setActiveTab}>
              <TabsList className="grid w-full grid-cols-3">
                <TabsTrigger value="spot">{t(isZh, "现货", "Spot")}</TabsTrigger>
                <TabsTrigger value="perpetual">{t(isZh, "永续", "Perpetual")}</TabsTrigger>
                <TabsTrigger value="liquidity">{t(isZh, "流动性", "Liquidity")}</TabsTrigger>
              </TabsList>

              <TabsContent value={activeTab} className="space-y-4 mt-4">
                <div className="grid grid-cols-2 gap-4">
                  <Button variant={side === "buy" ? "default" : "outline"} onClick={() => setSide("buy")}>{t(isZh, "买入", "Buy")}</Button>
                  <Button variant={side === "sell" ? "destructive" : "outline"} onClick={() => setSide("sell")}>{t(isZh, "卖出", "Sell")}</Button>
                </div>
                <div className="flex gap-2">
                  <Button variant={orderType === "market" ? "default" : "outline"} size="sm" onClick={() => setOrderType("market")}>{t(isZh, "市价", "Market")}</Button>
                  <Button variant={orderType === "limit" ? "default" : "outline"} size="sm" onClick={() => setOrderType("limit")}>{t(isZh, "限价", "Limit")}</Button>
                </div>
                {orderType === "limit" && (
                  <div className="space-y-2">
                    <Label>{t(isZh, "价格", "Price")} (USDT)</Label>
                    <Input type="number" value={price} onChange={(e) => setPrice(e.target.value)} placeholder="0.00" />
                  </div>
                )}
                <div className="space-y-2">
                  <Label>{t(isZh, "数量", "Amount")} (AIZC)</Label>
                  <Input type="number" value={amount} onChange={(e) => setAmount(e.target.value)} placeholder="0.00" />
                </div>
                <div className="flex gap-2">
                  <Button variant="outline" size="sm" onClick={() => setAmount(((balance?.aizc || 0) * 0.25).toString())}>25%</Button>
                  <Button variant="outline" size="sm" onClick={() => setAmount(((balance?.aizc || 0) * 0.5).toString())}>50%</Button>
                  <Button variant="outline" size="sm" onClick={() => setAmount(((balance?.aizc || 0) * 0.75).toString())}>75%</Button>
                  <Button variant="outline" size="sm" onClick={() => setAmount((balance?.aizc || 0).toString())}>100%</Button>
                </div>
                {orderType === "limit" && total > 0 && (
                  <div className="flex justify-between text-sm"><span>{t(isZh, "总价", "Total")}</span><span>{total.toFixed(4)} USDT</span></div>
                )}
                <Button className="w-full" variant={side === "buy" ? "default" : "destructive"} onClick={handleSubmitOrder} disabled={!amount || placeOrderMutation.isPending}>
                  {placeOrderMutation.isPending && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
                  {side === "buy" ? t(isZh, "买入 AIZC", "Buy AIZC") : t(isZh, "卖出 AIZC", "Sell AIZC")}
                </Button>
              </TabsContent>
            </Tabs>
          </CardContent>
        </Card>

        {/* Order Book & Trades */}
        <Card>
          <CardHeader><CardTitle>{t(isZh, "订单簿", "Order Book")}</CardTitle></CardHeader>
          <CardContent>
            <div className="space-y-2">
              <div className="flex justify-between text-xs text-muted-foreground mb-2">
                <span>{t(isZh, "价格", "Price")}</span><span>{t(isZh, "数量", "Amount")}</span><span>{t(isZh, "总计", "Total")}</span>
              </div>
              {obLoading ? <Skeleton className="h-32" /> : orderBook?.asks?.slice(0, 8).map((a, i) => (
                <div key={"ask-"+i} className="flex justify-between text-xs text-red-500 relative">
                  <span className="absolute left-0 top-0 bottom-0 bg-red-500/10" style={{width: Math.min((a.total / (orderBook?.maxTotal || 1)) * 100, 100) + "%"}} />
                  <span className="relative">{formatPrice(a.price)}</span><span className="relative">{formatAmount(a.amount)}</span><span className="relative">{formatAmount(a.total)}</span>
                </div>
              ))}
              <Separator className="my-2" />
              <div className="text-center py-2">
                <p className="text-lg font-bold">{formatPrice(ticker?.price)}</p>
                <p className="text-xs text-muted-foreground">USDT</p>
              </div>
              <Separator className="my-2" />
              {obLoading ? <Skeleton className="h-32" /> : orderBook?.bids?.slice(0, 8).map((b, i) => (
                <div key={"bid-"+i} className="flex justify-between text-xs text-green-500 relative">
                  <span className="absolute left-0 top-0 bottom-0 bg-green-500/10" style={{width: Math.min((b.total / (orderBook?.maxTotal || 1)) * 100, 100) + "%"}} />
                  <span className="relative">{formatPrice(b.price)}</span><span className="relative">{formatAmount(b.amount)}</span><span className="relative">{formatAmount(b.total)}</span>
                </div>
              ))}
            </div>
          </CardContent>
        </Card>
      </div>

      {/* Recent Trades */}
      <Card>
        <CardHeader><CardTitle className="flex items-center gap-2"><Activity className="h-5 w-5" />{t(isZh, "最近成交", "Recent Trades")}</CardTitle></CardHeader>
        <CardContent>
          {tradesLoading ? <Skeleton className="h-32" /> : (
            <div className="space-y-2">
              <div className="flex justify-between text-xs text-muted-foreground mb-2">
                <span>{t(isZh, "价格", "Price")}</span><span>{t(isZh, "数量", "Amount")}</span><span>{t(isZh, "时间", "Time")}</span>
              </div>
              {trades?.slice(0, 15).map((trade, i) => (
                <div key={i} className="flex justify-between text-xs">
                  <span className={trade.side === "buy" ? "text-green-500" : "text-red-500"}>{formatPrice(trade.price)}</span>
                  <span>{formatAmount(trade.amount)}</span>
                  <span className="text-muted-foreground">{new Date(trade.timestamp).toLocaleTimeString(isZh ? "zh-CN" : "en-US")}</span>
                </div>
              ))}
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
