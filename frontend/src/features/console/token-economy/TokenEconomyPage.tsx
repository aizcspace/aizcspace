// TokenEconomyPage.tsx - GAAS 专业交易平台 (完整交易所级别)
import { useState, useEffect, useRef, useCallback, useMemo } from 'react';
import {
  TrendingUp, TrendingDown, Search, FileText, ChevronDown, X, Activity, BarChart3, Settings,
  Lock, Unlock, Edit3, Calculator, Crosshair, MousePointer2, Menu, Percent, AlertTriangle,
  CheckCircle2, ChevronRight, Maximize2, Minimize2, Layers, Target, Flame, History,
  LineChart as LineChartIcon, CandlestickChart, AreaChart, Radar, Pause, Play, Square,
  RefreshCw, Download, Share2, Eye, EyeOff, GripVertical, MoreHorizontal, Filter,
  TrendingUp as TrendingUpIcon, ZoomIn, ZoomOut, Move, Type, Pencil, Ruler, ArrowRightLeft,
  Scan, Trash2, Copy, Save, Upload, Clock, Bell, BellRing, ChevronLeft, Info,
  PanelLeft, PanelRight, LayoutGrid, SplitSquareHorizontal, Fullscreen, Minimize,
  Magnet, AlignLeft, AlignRight, AlignCenter, Undo, Redo, Scissors, Plus, Minus,
  PenTool, Hash, Frame, RectangleHorizontal, Circle, Triangle, TextCursor
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import { useLanguage } from '@/context/LanguageContext';
import { useToast } from '@/hooks/use-toast';
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogFooter } from '@/components/ui/dialog';
import { ScrollArea } from '@/components/ui/scroll-area';
import { Tabs, TabsList, TabsTrigger, TabsContent } from '@/components/ui/tabs';
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { Slider } from '@/components/ui/slider';
import { Separator } from '@/components/ui/separator';
import { Switch } from '@/components/ui/switch';

// ==================== 类型定义 ====================
interface TokenMarketData {
  price: number; change24h: number; change7d: number; high24h: number; low24h: number;
  volume24h: number; marketCap: number; circulatingSupply: number; totalSupply: number;
}
interface OrderBookEntry { price: number; amount: number; total: number; }
interface Trade { id: string; price: number; amount: number; time: string; type: 'buy' | 'sell'; }
interface Position {
  id: string; symbol: string; logo: string; side: 'long' | 'short';
  entryPrice: number; markPrice: number; size: number; margin: number;
  pnl: number; pnlPercent: number; leverage: number;
  liquidationPrice: number; takeProfit?: number; stopLoss?: number;
}
interface Order {
  id: string; symbol: string; side: 'buy' | 'sell'; type: 'limit' | 'market' | 'stop';
  price: number; amount: number; filled: number; status: 'open' | 'partial' | 'filled' | 'cancelled';
  time: string;
}
interface Alert { id: string; symbol: string; type: 'price' | 'indicator'; condition: 'above' | 'below'; value: number; active: boolean; }
enum ProjectType { PLATFORM = 'platform', DEVELOPMENT = 'development', FINANCIAL = 'financial', VIDEO = 'video', ECOMMERCE = 'ecommerce' }
interface TokenProject {
  id: string; name: string; symbol: string; logo: string; type: ProjectType;
  description: string; longDescription: string; website?: string;
  status: 'trading' | 'upcoming' | 'ended';
  marketData: TokenMarketData;
  sourceWorkshop?: string;
}

// ==================== 模拟数据 ====================
const platformTokens: TokenProject[] = [
  { id: 'ait', name: 'AI Token', symbol: 'AIT', logo: '⚡', type: ProjectType.PLATFORM, description: 'GAAS平台实用代币', longDescription: 'AIT是GAAS平台的实用代币', website: 'https://ait.gaas.io', status: 'trading', marketData: { price: 0.0523, change24h: 2.45, change7d: 8.32, high24h: 0.0535, low24h: 0.0510, volume24h: 15234567, marketCap: 235000000, circulatingSupply: 4500000000, totalSupply: 10000000000 } },
  { id: 'aizc', name: 'AI Zone Coin', symbol: 'AIZC', logo: '🏛️', type: ProjectType.PLATFORM, description: 'GAAS平台治理代币', longDescription: 'AIZC是GAAS平台的治理代币', website: 'https://aizc.gaas.io', status: 'trading', marketData: { price: 2.456, change24h: -1.23, change7d: 5.67, high24h: 2.512, low24h: 2.398, volume24h: 8901234, marketCap: 876000000, circulatingSupply: 350000000, totalSupply: 1000000000 } },
];
const workshopTokens: TokenProject[] = [
  { id: 'dev-ai-coder', name: 'AI Coder', symbol: 'AICODER', logo: '💻', type: ProjectType.DEVELOPMENT, sourceWorkshop: '开发工作台', description: 'AI代码助手项目代币', longDescription: 'AI Coder是开发工作台中的AI代码助手项目代币', website: 'https://aicoder.gaas.io', status: 'trading', marketData: { price: 0.125, change24h: 15.32, change7d: 45.67, high24h: 0.132, low24h: 0.108, volume24h: 2345678, marketCap: 31250000, circulatingSupply: 25000000, totalSupply: 100000000 } },
  { id: 'fin-quant', name: 'Quant Trader', symbol: 'QUANT', logo: '📈', type: ProjectType.FINANCIAL, sourceWorkshop: '金融工作台', description: '量化交易策略市场代币', longDescription: 'Quant Trader是金融工作台中的量化交易项目代币', website: 'https://quant.gaas.io', status: 'trading', marketData: { price: 0.89, change24h: -5.21, change7d: 12.45, high24h: 0.95, low24h: 0.82, volume24h: 1234567, marketCap: 13350000, circulatingSupply: 15000000, totalSupply: 50000000 } },
];
const allTokens = [...platformTokens, ...workshopTokens];

const generateOrderBook = (centerPrice: number) => {
  const asks: OrderBookEntry[] = [];
  const bids: OrderBookEntry[] = [];
  let askTotal = 0, bidTotal = 0;
  for (let i = 1; i <= 20; i++) {
    const askPrice = centerPrice + i * 0.0001;
    const askAmount = 50000 + Math.random() * 150000;
    askTotal += askAmount;
    asks.push({ price: askPrice, amount: askAmount, total: askTotal });
    const bidPrice = centerPrice - i * 0.0001;
    const bidAmount = 50000 + Math.random() * 150000;
    bidTotal += bidAmount;
    bids.push({ price: bidPrice, amount: bidAmount, total: bidTotal });
  }
  return { asks, bids };
};

const mockTrades: Trade[] = Array.from({ length: 50 }, (_, i) => ({
  id: String(i), price: 0.0520 + Math.random() * 0.0005, amount: Math.floor(Math.random() * 10000) + 1000,
  time: `10:${23 - Math.floor(i/2)}:${45 - (i%2)*3}`, type: Math.random() > 0.5 ? 'buy' : 'sell'
}));

const mockPositions: Position[] = [
  { id: '1', symbol: 'AIT', logo: '⚡', side: 'long', entryPrice: 0.0485, markPrice: 0.0523, size: 50000, margin: 2500, pnl: 190, pnlPercent: 7.84, leverage: 5, liquidationPrice: 0.0388, takeProfit: 0.0600, stopLoss: 0.0450 },
  { id: '2', symbol: 'AIZC', logo: '🏛️', side: 'long', entryPrice: 2.32, markPrice: 2.456, size: 2000, margin: 4640, pnl: 272, pnlPercent: 5.86, leverage: 3, liquidationPrice: 1.74, takeProfit: 2.80, stopLoss: 2.10 },
  { id: '3', symbol: 'AICODER', logo: '💻', side: 'short', entryPrice: 0.145, markPrice: 0.125, size: 10000, margin: 1450, pnl: 200, pnlPercent: 13.79, leverage: 2, liquidationPrice: 0.2175, takeProfit: 0.110, stopLoss: 0.160 },
];

const mockOpenOrders: Order[] = [
  { id: 'ord1', symbol: 'AIT', side: 'buy', type: 'limit', price: 0.0510, amount: 10000, filled: 0, status: 'open', time: '10:30:25' },
  { id: 'ord2', symbol: 'AIZC', side: 'sell', type: 'limit', price: 2.50, amount: 500, filled: 0, status: 'open', time: '10:25:12' },
];

// ==================== 工具函数 ====================
const formatNumber = (num: number, decimals = 2) => {
  if (num >= 1e9) return `${(num / 1e9).toFixed(decimals)}B`;
  if (num >= 1e6) return `${(num / 1e6).toFixed(decimals)}M`;
  if (num >= 1e3) return `${(num / 1e3).toFixed(decimals)}K`;
  return num.toFixed(decimals);
};

// ==================== 订单簿深度图组件 ====================
function OrderBookDepthChart({ asks, bids, centerPrice }: { asks: OrderBookEntry[]; bids: OrderBookEntry[]; centerPrice: number }) {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const maxVolume = useMemo(() => Math.max(...asks.map(a => a.amount), ...bids.map(b => b.amount)), [asks, bids]);

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    const ctx = canvas.getContext('2d');
    if (!ctx) return;

    const dpr = window.devicePixelRatio || 1;
    const rect = canvas.getBoundingClientRect();
    canvas.width = rect.width * dpr;
    canvas.height = rect.height * dpr;
    ctx.scale(dpr, dpr);

    const width = rect.width;
    const height = rect.height;
    const padding = { top: 20, right: 10, bottom: 30, left: 60 };
    const chartWidth = width - padding.left - padding.right;
    const chartHeight = height - padding.top - padding.bottom;

    ctx.clearRect(0, 0, width, height);

    // 绘制卖单深度（红色）
    ctx.fillStyle = 'rgba(239, 68, 68, 0.3)';
    ctx.beginPath();
    ctx.moveTo(padding.left + chartWidth / 2, padding.top + chartHeight);
    const visibleAsks = asks.slice(0, 10).reverse();
    visibleAsks.forEach((ask, i) => {
      const x = padding.left + chartWidth / 2 + (i + 1) * (chartWidth / 2 / 10);
      const y = padding.top + chartHeight - (ask.amount / maxVolume) * chartHeight;
      ctx.lineTo(x, y);
    });
    ctx.lineTo(padding.left + chartWidth, padding.top + chartHeight);
    ctx.closePath();
    ctx.fill();

    // 绘制买单深度（绿色）
    ctx.fillStyle = 'rgba(34, 197, 94, 0.3)';
    ctx.beginPath();
    ctx.moveTo(padding.left + chartWidth / 2, padding.top + chartHeight);
    const visibleBids = bids.slice(0, 10);
    visibleBids.forEach((bid, i) => {
      const x = padding.left + chartWidth / 2 - (i + 1) * (chartWidth / 2 / 10);
      const y = padding.top + chartHeight - (bid.amount / maxVolume) * chartHeight;
      ctx.lineTo(x, y);
    });
    ctx.lineTo(padding.left, padding.top + chartHeight);
    ctx.closePath();
    ctx.fill();

    // 绘制中心价格线
    ctx.strokeStyle = '#3b82f6';
    ctx.lineWidth = 2;
    ctx.beginPath();
    ctx.moveTo(padding.left + chartWidth / 2, padding.top);
    ctx.lineTo(padding.left + chartWidth / 2, padding.top + chartHeight);
    ctx.stroke();

    ctx.fillStyle = '#fff';
    ctx.font = '11px sans-serif';
    ctx.textAlign = 'center';
    ctx.fillText(centerPrice.toFixed(4), padding.left + chartWidth / 2, padding.top + chartHeight + 18);

    ctx.fillStyle = '#94a3b8';
    ctx.textAlign = 'right';
    ctx.font = '10px sans-serif';
    ctx.fillText(formatNumber(maxVolume), padding.left - 5, padding.top + 10);
    ctx.fillText('0', padding.left - 5, padding.top + chartHeight);
  }, [asks, bids, centerPrice, maxVolume]);

  return <canvas ref={canvasRef} className="w-full h-full" />;
}

// ==================== 专业图表组件 (基于Canvas自主实现) ====================
function ProTradingChart({ token }: { token: TokenProject }) {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const containerRef = useRef<HTMLDivElement>(null);
  const [chartData, setChartData] = useState<any[]>([]);
  const [hoverData, setHoverData] = useState<any>(null);
  const [scale, setScale] = useState(1);
  const [offset, setOffset] = useState(0);
  const [chartType, setChartType] = useState<'candle' | 'line' | 'area'>('candle');
  const [drawingTool, setDrawingTool] = useState<string | null>(null);
  const [indicators, setIndicators] = useState<string[]>(['ma20', 'ma50']);
  const [isDragging, setIsDragging] = useState(false);
  const [dragStart, setDragStart] = useState({ x: 0, y: 0 });
  const [drawings, setDrawings] = useState<any[]>([]);

  // 生成模拟K线数据
  useEffect(() => {
    const data = [];
    let price = token.marketData.price;
    const now = Date.now();
    for (let i = 100; i >= 0; i--) {
      const time = now - i * 3600000;
      const open = price * (1 + (Math.random() - 0.5) * 0.02);
      const close = price * (1 + (Math.random() - 0.5) * 0.02);
      const high = Math.max(open, close) * (1 + Math.random() * 0.01);
      const low = Math.min(open, close) * (1 - Math.random() * 0.01);
      const volume = Math.floor(Math.random() * 1000000);
      data.push({ time, open, high, low, close, volume });
      price = close;
    }
    setChartData(data);
  }, [token]);

  // 计算指标
  const calculateMA = (data: any[], period: number) => {
    return data.map((d, i) => {
      if (i < period - 1) return { ...d, ma: null };
      const sum = data.slice(i - period + 1, i + 1).reduce((acc, v) => acc + v.close, 0);
      return { ...d, ma: sum / period };
    });
  };

  // 绘制图表
  useEffect(() => {
    if (!canvasRef.current || chartData.length === 0) return;
    const canvas = canvasRef.current;
    const ctx = canvas.getContext('2d');
    if (!ctx) return;

    const dpr = window.devicePixelRatio || 1;
    const rect = canvas.getBoundingClientRect();
    canvas.width = rect.width * dpr;
    canvas.height = rect.height * dpr;
    ctx.scale(dpr, dpr);

    const width = rect.width;
    const height = rect.height;
    const padding = { top: 10, right: 60, bottom: 30, left: 10 };
    const chartWidth = width - padding.left - padding.right;
    const chartHeight = height - padding.top - padding.bottom;

    // 清空画布
    ctx.fillStyle = 'transparent';
    ctx.fillRect(0, 0, width, height);

    const visibleData = chartData.slice(offset, Math.min(chartData.length, offset + Math.floor(100 / scale)));
    if (visibleData.length === 0) return;

    const prices = visibleData.map(d => [d.open, d.high, d.low, d.close]).flat();
    const minPrice = Math.min(...prices) * 0.99;
    const maxPrice = Math.max(...prices) * 1.01;
    const priceRange = maxPrice - minPrice;

    const getX = (i: number) => padding.left + (i / (visibleData.length - 1)) * chartWidth;
    const getY = (price: number) => padding.top + chartHeight - ((price - minPrice) / priceRange) * chartHeight;

    // 绘制网格
    ctx.strokeStyle = 'rgba(148, 163, 184, 0.1)';
    ctx.lineWidth = 1;
    for (let i = 0; i <= 5; i++) {
      const y = padding.top + (chartHeight / 5) * i;
      ctx.beginPath();
      ctx.moveTo(padding.left, y);
      ctx.lineTo(padding.left + chartWidth, y);
      ctx.stroke();

      const price = maxPrice - (priceRange / 5) * i;
      ctx.fillStyle = '#94a3b8';
      ctx.font = '10px monospace';
      ctx.textAlign = 'left';
      ctx.fillText(price.toFixed(6), padding.left + chartWidth + 5, y + 3);
    }

    // 绘制K线
    const candleWidth = (chartWidth / visibleData.length) * 0.7;
    visibleData.forEach((d, i) => {
      const x = getX(i);
      const isUp = d.close >= d.open;
      const color = isUp ? '#22c55e' : '#ef4444';

      ctx.fillStyle = color;
      ctx.strokeStyle = color;
      ctx.lineWidth = 1;

      if (chartType === 'candle') {
        // 影线
        ctx.beginPath();
        ctx.moveTo(x, getY(d.high));
        ctx.lineTo(x, getY(d.low));
        ctx.stroke();

        // 实体
        const bodyTop = getY(Math.max(d.open, d.close));
        const bodyBottom = getY(Math.min(d.open, d.close));
        const bodyHeight = Math.max(1, bodyBottom - bodyTop);
        ctx.fillRect(x - candleWidth / 2, bodyTop, candleWidth, bodyHeight);
      } else if (chartType === 'line') {
        if (i > 0) {
          ctx.beginPath();
          ctx.moveTo(getX(i - 1), getY(visibleData[i - 1].close));
          ctx.lineTo(x, getY(d.close));
          ctx.strokeStyle = '#3b82f6';
          ctx.lineWidth = 2;
          ctx.stroke();
        }
      } else if (chartType === 'area') {
        // 面积图实现
      }
    });

    // 绘制指标
    if (indicators.includes('ma20')) {
      const maData = calculateMA(chartData, 20).slice(offset, offset + visibleData.length);
      ctx.beginPath();
      ctx.strokeStyle = '#3b82f6';
      ctx.lineWidth = 1;
      let started = false;
      maData.forEach((d, i) => {
        if (d.ma === null) return;
        const x = getX(i);
        const y = getY(d.ma);
        if (!started) { ctx.moveTo(x, y); started = true; }
        else { ctx.lineTo(x, y); }
      });
      ctx.stroke();
    }

    if (indicators.includes('ma50')) {
      const maData = calculateMA(chartData, 50).slice(offset, offset + visibleData.length);
      ctx.beginPath();
      ctx.strokeStyle = '#f59e0b';
      ctx.lineWidth = 1;
      let started = false;
      maData.forEach((d, i) => {
        if (d.ma === null) return;
        const x = getX(i);
        const y = getY(d.ma);
        if (!started) { ctx.moveTo(x, y); started = true; }
        else { ctx.lineTo(x, y); }
      });
      ctx.stroke();
    }

    // 绘制用户绘图
    drawings.forEach((drawing: any) => {
      ctx.strokeStyle = '#3b82f6';
      ctx.lineWidth = 2;
      ctx.beginPath();
      ctx.moveTo(drawing.x1, drawing.y1);
      ctx.lineTo(drawing.x2, drawing.y2);
      ctx.stroke();
    });
  }, [chartData, chartType, indicators, scale, offset, drawings]);

  const handleMouseMove = (e: React.MouseEvent) => {
    if (!canvasRef.current) return;
    const rect = canvasRef.current.getBoundingClientRect();
    const x = e.clientX - rect.left;
    const y = e.clientY - rect.top;

    if (isDragging && drawingTool) {
      // 实时绘制预览
    }

    // 计算悬停数据
    const visibleData = chartData.slice(offset, Math.min(chartData.length, offset + Math.floor(100 / scale)));
    const index = Math.floor((x - 10) / ((rect.width - 70) / visibleData.length));
    if (index >= 0 && index < visibleData.length) {
      setHoverData(visibleData[index]);
    }
  };

  const handleMouseDown = (e: React.MouseEvent) => {
    if (drawingTool) {
      const rect = canvasRef.current?.getBoundingClientRect();
      if (rect) {
        setDragStart({ x: e.clientX - rect.left, y: e.clientY - rect.top });
        setIsDragging(true);
      }
    }
  };

  const handleMouseUp = (e: React.MouseEvent) => {
    if (isDragging && drawingTool) {
      const rect = canvasRef.current?.getBoundingClientRect();
      if (rect) {
        const x2 = e.clientX - rect.left;
        const y2 = e.clientY - rect.top;
        setDrawings([...drawings, { x1: dragStart.x, y1: dragStart.y, x2, y2, tool: drawingTool }]);
        setIsDragging(false);
      }
    }
  };

  const handleWheel = (e: React.WheelEvent) => {
    e.preventDefault();
    if (e.deltaY < 0) {
      setScale(Math.min(scale * 1.1, 5));
    } else {
      setScale(Math.max(scale / 1.1, 0.2));
    }
  };

  return (
    <div ref={containerRef} className="h-full w-full flex flex-col">
      {/* 顶部工具栏 */}
      <div className="h-9 px-2 flex items-center gap-1 border-b border-white/10 bg-slate-900/60">
        <div className="flex items-center gap-0.5">
          <Tooltip><TooltipTrigger><Button variant="ghost" size="icon" className="h-7 w-7 text-gray-400 hover:text-white hover:bg-white/10" onClick={() => setDrawingTool(null)}><MousePointer2 className="h-3.5 w-3.5" /></Button></TooltipTrigger><TooltipContent>光标</TooltipContent></Tooltip>
          <Tooltip><TooltipTrigger><Button variant="ghost" size="icon" className="h-7 w-7 text-gray-400 hover:text-white hover:bg-white/10" onClick={() => setDrawingTool('crosshair')}><Crosshair className="h-3.5 w-3.5" /></Button></TooltipTrigger><TooltipContent>十字准星</TooltipContent></Tooltip>
          <Tooltip><TooltipTrigger><Button variant="ghost" size="icon" className="h-7 w-7 text-gray-400 hover:text-white hover:bg-white/10" onClick={() => setDrawingTool('trend')}><TrendingUpIcon className="h-3.5 w-3.5" /></Button></TooltipTrigger><TooltipContent>趋势线</TooltipContent></Tooltip>
        </div>
        <Separator orientation="vertical" className="h-5 bg-white/10" />
        <div className="flex items-center gap-0.5">
          <Tooltip><TooltipTrigger><Button variant={chartType === 'candle' ? 'secondary' : 'ghost'} size="icon" className={`h-7 w-7 ${chartType === 'candle' ? 'bg-white/10 text-white' : 'text-gray-400 hover:text-white hover:bg-white/10'}`} onClick={() => setChartType('candle')}><CandlestickChart className="h-3.5 w-3.5" /></Button></TooltipTrigger><TooltipContent>K线</TooltipContent></Tooltip>
          <Tooltip><TooltipTrigger><Button variant={chartType === 'line' ? 'secondary' : 'ghost'} size="icon" className={`h-7 w-7 ${chartType === 'line' ? 'bg-white/10 text-white' : 'text-gray-400 hover:text-white hover:bg-white/10'}`} onClick={() => setChartType('line')}><LineChartIcon className="h-3.5 w-3.5" /></Button></TooltipTrigger><TooltipContent>折线</TooltipContent></Tooltip>
          <Tooltip><TooltipTrigger><Button variant={chartType === 'area' ? 'secondary' : 'ghost'} size="icon" className={`h-7 w-7 ${chartType === 'area' ? 'bg-white/10 text-white' : 'text-gray-400 hover:text-white hover:bg-white/10'}`} onClick={() => setChartType('area')}><AreaChart className="h-3.5 w-3.5" /></Button></TooltipTrigger><TooltipContent>面积</TooltipContent></Tooltip>
        </div>
        <Separator orientation="vertical" className="h-5 bg-white/10" />
        <div className="flex items-center gap-0.5">
          <Tooltip><TooltipTrigger><Button variant="ghost" size="icon" className="h-7 w-7 text-gray-400 hover:text-white hover:bg-white/10" onClick={() => setScale(scale * 1.2)}><ZoomIn className="h-3.5 w-3.5" /></Button></TooltipTrigger><TooltipContent>放大</TooltipContent></Tooltip>
          <Tooltip><TooltipTrigger><Button variant="ghost" size="icon" className="h-7 w-7 text-gray-400 hover:text-white hover:bg-white/10" onClick={() => setScale(Math.max(scale / 1.2, 0.2))}><ZoomOut className="h-3.5 w-3.5" /></Button></TooltipTrigger><TooltipContent>缩小</TooltipContent></Tooltip>
        </div>
        <div className="flex-1" />
        {indicators.includes('ma20') && <Badge variant="outline" className="text-[10px] h-5 border-white/20 text-gray-300">MA20</Badge>}
        {indicators.includes('ma50') && <Badge variant="outline" className="text-[10px] h-5 border-white/20 text-gray-300">MA50</Badge>}
      </div>

      {/* OHLCV 数据 */}
      <div className="h-7 px-2 flex items-center gap-4 border-b border-white/10 bg-slate-900/40">
        {hoverData ? (
          <div className="flex items-center gap-4 text-xs font-mono">
            <span className="text-gray-400">O <span className="text-white">{hoverData.open.toFixed(6)}</span></span>
            <span className="text-gray-400">H <span className="text-white">{hoverData.high.toFixed(6)}</span></span>
            <span className="text-gray-400">L <span className="text-white">{hoverData.low.toFixed(6)}</span></span>
            <span className="text-gray-400">C <span className={hoverData.close >= hoverData.open ? 'text-emerald-400' : 'text-red-400'}>{hoverData.close.toFixed(6)}</span></span>
            <span className="text-gray-400">Vol <span className="text-white">{formatNumber(hoverData.volume)}</span></span>
          </div>
        ) : (
          <div className="text-xs text-gray-500">移动鼠标查看详细数据</div>
        )}
      </div>

      {/* 图表画布 */}
      <canvas
        ref={canvasRef}
        className="flex-1 min-h-0 cursor-crosshair"
        onMouseMove={handleMouseMove}
        onMouseDown={handleMouseDown}
        onMouseUp={handleMouseUp}
        onWheel={handleWheel}
      />

      {/* 底部状态栏 */}
      <div className="h-6 px-2 flex items-center justify-between border-t border-white/10 bg-slate-900/40 text-[10px] text-gray-500">
        <div className="flex items-center gap-3">
          <span>ProChart Engine</span>
          <span>{token.symbol}/USDT</span>
        </div>
        <div className="flex items-center gap-3">
          <span>缩放: {(scale * 100).toFixed(0)}%</span>
          <span>{new Date().toLocaleTimeString()}</span>
        </div>
      </div>
    </div>
  );
}

// ==================== 持仓操作弹窗 ====================
function PositionActionDialog({ position, isOpen, onClose, action }: { position: Position | null; isOpen: boolean; onClose: () => void; action: 'close' | 'edit' | 'tp_sl' | null }) {
  const { toast } = useToast();
  if (!position || !action) return null;

  const handleAction = () => {
    toast({ title: `${action === 'close' ? '平仓' : action === 'edit' ? '修改' : '止盈止损'}成功`, description: `${position.symbol} 操作已完成` });
    onClose();
  };

  return (
    <Dialog open={isOpen} onOpenChange={onClose}>
      <DialogContent className="max-w-md bg-slate-900 border border-white/10 text-white">
        <DialogHeader>
          <DialogTitle className="text-white">
            {action === 'close' ? '平仓' : action === 'edit' ? '修改限价' : '设置止盈止损'} - {position.symbol}
          </DialogTitle>
        </DialogHeader>
        <div className="space-y-4 py-4">
          {action === 'close' && (
            <>
              <div className="grid grid-cols-2 gap-4">
                <div className="p-3 bg-slate-800/50 rounded border border-white/10"><div className="text-xs text-gray-400">持仓量</div><div className="font-medium text-white">{position.size.toLocaleString()}</div></div>
                <div className="p-3 bg-slate-800/50 rounded border border-white/10"><div className="text-xs text-gray-400">当前盈亏</div><div className={`font-medium ${position.pnl >= 0 ? 'text-emerald-400' : 'text-red-400'}`}>{position.pnl >= 0 ? '+' : ''}${position.pnl.toFixed(2)}</div></div>
              </div>
              <div className="text-sm text-gray-400">确定要平仓吗？此操作不可撤销。</div>
            </>
          )}
          {action === 'edit' && (
            <div className="space-y-3">
              <div><label className="text-xs text-gray-400">当前价格</label><Input value={position.markPrice.toFixed(6)} readOnly className="bg-white/5 border-white/10 text-white" /></div>
              <div><label className="text-xs text-gray-400">目标价格</label><Input type="number" placeholder="输入目标价格" className="bg-white/5 border-white/10 text-white placeholder:text-gray-500" /></div>
            </div>
          )}
          {action === 'tp_sl' && (
            <div className="space-y-3">
              <div><label className="text-xs text-gray-400">止盈价格</label><Input type="number" defaultValue={position.takeProfit} placeholder="止盈价格" className="bg-white/5 border-white/10 text-white placeholder:text-gray-500" /></div>
              <div><label className="text-xs text-gray-400">止损价格</label><Input type="number" defaultValue={position.stopLoss} placeholder="止损价格" className="bg-white/5 border-white/10 text-white placeholder:text-gray-500" /></div>
              <div><label className="text-xs text-gray-400">追踪止损 (%)</label><Slider defaultValue={[0]} max={10} step={0.1} /></div>
            </div>
          )}
        </div>
        <DialogFooter>
          <Button variant="outline" onClick={onClose} className="border-white/10 text-gray-300 hover:bg-white/10 hover:text-white">取消</Button>
          <Button onClick={handleAction} variant={action === 'close' ? 'destructive' : 'default'}>
            {action === 'close' ? '确认平仓' : action === 'edit' ? '确认修改' : '确认设置'}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

// ==================== 主页面 ====================
export default function TokenEconomyPage() {
  const { isZh } = useLanguage();
  const { toast } = useToast();
  const [selectedToken, setSelectedToken] = useState<TokenProject>(platformTokens[0]);
  const [showTokenList, setShowTokenList] = useState(false);
  const [timeframe, setTimeframe] = useState('1H');
  const [orderType, setOrderType] = useState<'market' | 'limit'>('limit');
  const [side, setSide] = useState<'buy' | 'sell'>('buy');
  const [amount, setAmount] = useState('');
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [showDetail, setShowDetail] = useState(false);
  const [activePanel, setActivePanel] = useState<'orderbook' | 'trades'>('orderbook');
  const [showPositions, setShowPositions] = useState(true);
  const [positionAction, setPositionAction] = useState<{ position: Position | null; action: 'close' | 'edit' | 'tp_sl' | null }>({ position: null, action: null });
  const [orderBookView, setOrderBookView] = useState<'list' | 'depth'>('depth');

  const orderBook = useMemo(() => generateOrderBook(selectedToken.marketData.price), [selectedToken]);
  const total = amount ? (parseFloat(amount) * selectedToken.marketData.price).toFixed(2) : '0.00';

  const handleSubmit = async () => {
    if (!amount) { toast({ title: '请输入数量', variant: 'destructive' }); return; }
    setIsSubmitting(true);
    await new Promise(r => setTimeout(r, 500));
    toast({ title: '订单提交成功' });
    setAmount('');
    setIsSubmitting(false);
  };

  return (
    <TooltipProvider>
      <div className="h-full w-full flex flex-col overflow-hidden">
        {/* 顶部工具栏 */}
        <div className="h-12 px-3 flex items-center justify-between border-b border-white/10 bg-slate-900/80 backdrop-blur-xl shrink-0">
          <div className="flex items-center gap-3">
            {/* 交易对选择器 */}
            <div className="relative">
              <button onClick={() => setShowTokenList(!showTokenList)} className="flex items-center gap-2 px-3 py-1.5 bg-white/5 hover:bg-white/10 border border-white/10 rounded transition-colors">
                <span className="text-lg">{selectedToken.logo}</span>
                <div className="text-left">
                  <div className="text-sm font-semibold text-white">{selectedToken.symbol}/USDT</div>
                  <div className="text-[10px] text-gray-400">{selectedToken.name}</div>
                </div>
                <ChevronDown className="w-4 h-4 text-gray-400" />
              </button>
              {showTokenList && (
                <div className="absolute top-full left-0 mt-1 w-56 bg-slate-900 border border-white/10 rounded shadow-2xl z-50">
                  <div className="p-2 border-b border-white/10"><Input placeholder="搜索代币" className="h-7 text-xs bg-white/5 border-white/10 text-white placeholder:text-gray-500" /></div>
                  <ScrollArea className="h-48">
                    {allTokens.map(t => (
                      <button key={t.id} onClick={() => { setSelectedToken(t); setShowTokenList(false); }} className="w-full flex items-center gap-2 p-2 hover:bg-white/5 text-left">
                        <span>{t.logo}</span>
                        <div className="flex-1 min-w-0"><div className="text-sm font-medium text-white">{t.symbol}</div><div className="text-xs text-gray-400">{t.name}</div></div>
                        <div className="text-right"><div className="text-sm text-white">${t.marketData.price.toFixed(4)}</div><div className={`text-xs ${t.marketData.change24h >= 0 ? 'text-emerald-400' : 'text-red-400'}`}>{t.marketData.change24h > 0 ? '+' : ''}{t.marketData.change24h.toFixed(2)}%</div></div>
                      </button>
                    ))}
                  </ScrollArea>
                </div>
              )}
            </div>
            {/* 价格信息 */}
            <div className="flex items-center gap-4 text-sm">
              <div className={`text-xl font-bold ${selectedToken.marketData.change24h >= 0 ? 'text-emerald-400' : 'text-red-400'}`}>${selectedToken.marketData.price.toFixed(4)}</div>
              <div className={`text-xs ${selectedToken.marketData.change24h >= 0 ? 'text-emerald-400' : 'text-red-400'}`}>{selectedToken.marketData.change24h > 0 ? '+' : ''}{selectedToken.marketData.change24h.toFixed(2)}%</div>
              <div className="hidden md:flex gap-3 text-xs">
                <div><span className="text-gray-400">高</span> <span className="font-medium text-white">${selectedToken.marketData.high24h.toFixed(4)}</span></div>
                <div><span className="text-gray-400">低</span> <span className="font-medium text-white">${selectedToken.marketData.low24h.toFixed(4)}</span></div>
                <div><span className="text-gray-400">24h量</span> <span className="font-medium text-white">${formatNumber(selectedToken.marketData.volume24h)}</span></div>
              </div>
            </div>
          </div>
          <div className="flex items-center gap-2">
            <div className="flex gap-0.5">
              {['1m', '5m', '15m', '1H', '4H', '1D', '1W', '1M'].map(tf => (
                <button key={tf} onClick={() => setTimeframe(tf)} className={`px-2 py-1 text-[10px] font-medium rounded transition-colors ${timeframe === tf ? 'bg-white/10 text-white' : 'text-gray-400 hover:text-gray-200 hover:bg-white/5'}`}>{tf}</button>
              ))}
            </div>
            <Button variant="ghost" size="sm" onClick={() => setShowDetail(true)} className="text-gray-400 hover:text-white hover:bg-white/10"><FileText className="w-4 h-4" /></Button>
          </div>
        </div>

        {/* 主体区域 */}
        <div className="flex-1 flex overflow-hidden">
          {/* 左侧栏 */}
          <div className="w-72 flex flex-col border-r border-white/10 shrink-0">
            {/* 市场列表 */}
            <div className="flex-1 min-h-0">
              <div className="h-8 px-3 flex items-center justify-between border-b border-white/10">
                <span className="text-xs font-medium text-white">市场</span>
                <select className="text-[10px] bg-slate-800 border border-white/10 text-gray-300 rounded px-1"><option>全部</option><option>平台</option><option>开发</option></select>
              </div>
              <ScrollArea className="h-full">
                {allTokens.map(t => (
                  <button key={t.id} onClick={() => setSelectedToken(t)} className={`w-full flex items-center gap-2 p-2 transition-colors ${selectedToken.id === t.id ? 'bg-white/10' : 'hover:bg-white/5'}`}>
                    <span className="text-base">{t.logo}</span>
                    <div className="flex-1 min-w-0"><div className="text-xs font-medium text-white">{t.symbol}</div><div className="text-[10px] text-gray-400">Vol {formatNumber(t.marketData.volume24h)}</div></div>
                    <div className="text-right"><div className="text-xs text-white">${t.marketData.price.toFixed(4)}</div><div className={`text-[10px] ${t.marketData.change24h >= 0 ? 'text-emerald-400' : 'text-red-400'}`}>{t.marketData.change24h > 0 ? '+' : ''}{t.marketData.change24h.toFixed(1)}%</div></div>
                  </button>
                ))}
              </ScrollArea>
            </div>

            {/* 订单簿/深度图区域 */}
            <div className="h-96 border-t border-white/10 flex flex-col">
              <div className="flex border-b border-white/10">
                <button onClick={() => setOrderBookView('depth')} className={`flex-1 py-2 text-xs font-medium ${orderBookView === 'depth' ? 'text-white border-b-2 border-white/40' : 'text-gray-400'}`}>深度图</button>
                <button onClick={() => setOrderBookView('list')} className={`flex-1 py-2 text-xs font-medium ${orderBookView === 'list' ? 'text-white border-b-2 border-white/40' : 'text-gray-400'}`}>订单簿</button>
                <button onClick={() => setActivePanel('trades')} className={`flex-1 py-2 text-xs font-medium ${activePanel === 'trades' && orderBookView === 'list' ? 'text-white border-b-2 border-white/40' : 'text-gray-400'}`}>成交</button>
              </div>
              {orderBookView === 'depth' ? (
                <div className="flex-1 p-2">
                  <OrderBookDepthChart asks={orderBook.asks} bids={orderBook.bids} centerPrice={selectedToken.marketData.price} />
                </div>
              ) : (
                <div className="flex-1 overflow-hidden">
                  {activePanel === 'orderbook' ? (
                    <>
                      <div className="grid grid-cols-3 gap-1 px-2 py-1 text-[10px] text-gray-500 border-b border-white/10">
                        <span>价格</span><span className="text-right">数量</span><span className="text-right">累计</span>
                      </div>
                      <div className="space-y-px max-h-32 overflow-hidden">
                        {orderBook.asks.slice(0, 8).reverse().map((ask, i) => (
                          <div key={`ask-${i}`} className="grid grid-cols-3 gap-1 px-2 py-0.5 text-[10px] hover:bg-red-500/5">
                            <span className="text-red-400">{ask.price.toFixed(6)}</span>
                            <span className="text-right text-gray-500">{(ask.amount/1000).toFixed(2)}K</span>
                            <span className="text-right text-gray-500">{(ask.total/1000).toFixed(2)}K</span>
                          </div>
                        ))}
                      </div>
                      <div className="py-1 text-center text-sm font-bold text-white border-y border-white/10">${selectedToken.marketData.price.toFixed(4)}</div>
                      <div className="space-y-px max-h-32 overflow-hidden">
                        {orderBook.bids.slice(0, 8).map((bid, i) => (
                          <div key={`bid-${i}`} className="grid grid-cols-3 gap-1 px-2 py-0.5 text-[10px] hover:bg-green-500/5">
                            <span className="text-emerald-400">{bid.price.toFixed(6)}</span>
                            <span className="text-right text-gray-500">{(bid.amount/1000).toFixed(2)}K</span>
                            <span className="text-right text-gray-500">{(bid.total/1000).toFixed(2)}K</span>
                          </div>
                        ))}
                      </div>
                    </>
                  ) : (
                    <ScrollArea className="h-full">
                      {mockTrades.map((t, i) => (
                        <div key={i} className="grid grid-cols-3 gap-1 px-2 py-0.5 text-[10px]">
                          <span className={t.type === 'buy' ? 'text-emerald-400' : 'text-red-400'}>${t.price.toFixed(6)}</span>
                          <span className="text-right text-gray-500">{t.amount.toLocaleString()}</span>
                          <span className="text-right text-gray-500">{t.time}</span>
                        </div>
                      ))}
                    </ScrollArea>
                  )}
                </div>
              )}
            </div>
          </div>

          {/* 中间主区域 - 专业图表 */}
          <div className="flex-1 flex flex-col min-w-0">
            <ProTradingChart token={selectedToken} />
          </div>

          {/* 右侧栏 */}
          <div className="w-80 flex flex-col border-l border-white/10 shrink-0">
            {/* 交易表单 */}
            <div className="flex-1 min-h-0 overflow-auto scrollbar-hide">
              <div className="flex border-b border-white/10">
                <button onClick={() => setOrderType('limit')} className={`flex-1 py-2 text-xs font-medium ${orderType === 'limit' ? 'text-white border-b-2 border-white/40' : 'text-gray-400'}`}>限价</button>
                <button onClick={() => setOrderType('market')} className={`flex-1 py-2 text-xs font-medium ${orderType === 'market' ? 'text-white border-b-2 border-white/40' : 'text-gray-400'}`}>市价</button>
              </div>
              <div className="p-3 space-y-3">
                <div className="grid grid-cols-2 gap-2">
                  <button onClick={() => setSide('buy')} className={`py-2 text-sm font-medium rounded transition-colors ${side === 'buy' ? 'bg-green-600 hover:bg-green-500 text-white' : 'bg-white/5 text-gray-400'}`}>买入 {selectedToken.symbol}</button>
                  <button onClick={() => setSide('sell')} className={`py-2 text-sm font-medium rounded transition-colors ${side === 'sell' ? 'bg-red-600 hover:bg-red-500 text-white' : 'bg-white/5 text-gray-400'}`}>卖出 {selectedToken.symbol}</button>
                </div>
                {orderType === 'limit' && (
                  <div>
                    <label className="text-[10px] text-gray-400">价格 (USDT)</label>
                    <Input type="number" defaultValue={selectedToken.marketData.price.toFixed(6)} className="h-8 text-sm bg-white/5 border-white/10 text-white placeholder:text-gray-500" />
                  </div>
                )}
                <div>
                  <label className="text-[10px] text-gray-400">数量 ({selectedToken.symbol})</label>
                  <Input type="number" value={amount} onChange={(e) => setAmount(e.target.value)} placeholder="0.00" className="h-8 text-sm bg-white/5 border-white/10 text-white placeholder:text-gray-500" />
                  <div className="flex justify-between text-[10px] text-gray-400 mt-1"><span>可用: 50,000 {selectedToken.symbol}</span></div>
                </div>
                <div className="grid grid-cols-4 gap-1">
                  {['25%', '50%', '75%', '100%'].map(p => (
                    <button key={p} onClick={() => setAmount(String(parseFloat(p) * 12500 / 100))} className="py-1 text-[10px] bg-white/5 hover:bg-white/10 text-gray-400 rounded transition-colors">{p}</button>
                  ))}
                </div>
                <div>
                  <label className="text-[10px] text-gray-400">预估总额 (USDT)</label>
                  <Input type="text" value={total} readOnly className="h-8 text-sm bg-white/5 border-white/10 text-white" />
                </div>
                <button onClick={handleSubmit} disabled={isSubmitting} className={`w-full py-2 text-sm font-semibold rounded transition-colors ${side === 'buy' ? 'bg-green-600 hover:bg-green-500 text-white' : 'bg-red-600 hover:bg-red-500 text-white'} disabled:opacity-50`}>
                  {isSubmitting ? '...' : `${side === 'buy' ? '买入' : '卖出'} ${selectedToken.symbol}`}
                </button>
              </div>
              {/* 资产概览 */}
              <div className="border-t border-white/10 p-3">
                <div className="text-xs font-medium text-gray-400 mb-2">资产概览</div>
                <div className="space-y-1 bg-slate-800/50 rounded-lg p-3 border border-white/10">
                  <div className="flex justify-between text-xs"><span className="text-gray-400">{selectedToken.symbol}</span><span className="text-white">50,000.00</span></div>
                  <div className="flex justify-between text-xs"><span className="text-gray-400">USDT</span><span className="text-white">1,250.50</span></div>
                </div>
                <div className="mt-2 pt-2 border-t border-white/10">
                  <div className="flex justify-between text-xs"><span className="text-gray-400">总资产估值</span><span className="font-medium text-white">$12,456.78</span></div>
                  <div className="text-xs text-emerald-400 text-right">+5.23% (+$618.23)</div>
                </div>
              </div>
            </div>

            {/* 持仓列表（带完整操作） */}
            {showPositions && (
              <div className="h-72 border-t border-white/10 flex flex-col">
                <div className="h-8 px-3 flex items-center justify-between border-b border-white/10">
                  <span className="text-xs font-medium text-white">当前持仓</span>
                  <button onClick={() => setShowPositions(false)} className="text-gray-400 hover:text-white transition-colors"><X className="w-4 h-4" /></button>
                </div>
                <Tabs defaultValue="positions" className="flex-1">
                  <TabsList className="w-full h-8 bg-slate-800/50">
                    <TabsTrigger value="positions" className="flex-1 text-xs data-[state=active]:bg-white/10 data-[state=active]:text-white text-gray-400">持仓</TabsTrigger>
                    <TabsTrigger value="orders" className="flex-1 text-xs data-[state=active]:bg-white/10 data-[state=active]:text-white text-gray-400">委托</TabsTrigger>
                    <TabsTrigger value="history" className="flex-1 text-xs data-[state=active]:bg-white/10 data-[state=active]:text-white text-gray-400">历史</TabsTrigger>
                  </TabsList>
                  <TabsContent value="positions" className="h-full">
                    <ScrollArea className="h-56">
                      {mockPositions.map(pos => (
                        <div key={pos.id} className="p-2 border-b border-white/10 hover:bg-white/5 group transition-colors">
                          <div className="flex items-center justify-between mb-1">
                            <div className="flex items-center gap-2">
                              <span className="text-sm">{pos.logo}</span>
                              <span className="text-xs font-medium text-white">{pos.symbol}</span>
                              <span className={`text-[10px] px-1 rounded border ${pos.side === 'long' ? 'bg-emerald-500/10 text-emerald-400 border-emerald-500/20' : 'bg-red-500/10 text-red-400 border-red-500/20'}`}>{pos.side === 'long' ? '多' : '空'} {pos.leverage}x</span>
                            </div>
                            <span className={`text-xs font-medium ${pos.pnl >= 0 ? 'text-emerald-400' : 'text-red-400'}`}>{pos.pnl >= 0 ? '+' : ''}{pos.pnlPercent.toFixed(2)}%</span>
                          </div>
                          <div className="grid grid-cols-2 gap-x-4 gap-y-0.5 text-[10px] mb-2">
                            <div className="text-gray-400">持仓: <span className="text-gray-200">{pos.size.toLocaleString()}</span></div>
                            <div className="text-gray-400">开仓: <span className="text-gray-200">${pos.entryPrice.toFixed(4)}</span></div>
                            <div className="text-gray-400">保证金: <span className="text-gray-200">${pos.margin.toFixed(2)}</span></div>
                            <div className="text-gray-400">盈亏: <span className={pos.pnl >= 0 ? 'text-emerald-400' : 'text-red-400'}>{pos.pnl >= 0 ? '+' : ''}${pos.pnl.toFixed(2)}</span></div>
                          </div>
                          {/* 操作按钮 */}
                          <div className="flex gap-1 opacity-0 group-hover:opacity-100 transition-opacity">
                            <Button size="sm" variant="outline" className="flex-1 h-6 text-[10px] border-white/10 text-gray-300 hover:bg-white/10 hover:text-white" onClick={() => setPositionAction({ position: pos, action: 'close' })}>平仓</Button>
                            <Button size="sm" variant="outline" className="flex-1 h-6 text-[10px] border-white/10 text-gray-300 hover:bg-white/10 hover:text-white" onClick={() => setPositionAction({ position: pos, action: 'edit' })}>限价</Button>
                            <Button size="sm" variant="outline" className="flex-1 h-6 text-[10px] border-white/10 text-gray-300 hover:bg-white/10 hover:text-white" onClick={() => setPositionAction({ position: pos, action: 'tp_sl' })}>止盈损</Button>
                          </div>
                        </div>
                      ))}
                    </ScrollArea>
                  </TabsContent>
                  <TabsContent value="orders" className="h-full">
                    <ScrollArea className="h-56">
                      {mockOpenOrders.map(order => (
                        <div key={order.id} className="p-2 border-b border-white/10">
                          <div className="flex items-center justify-between mb-1">
                            <div className="flex items-center gap-2">
                              <span className="text-xs font-medium text-white">{order.symbol}</span>
                              <Badge variant={order.side === 'buy' ? 'default' : 'destructive'} className="text-[10px]">{order.side === 'buy' ? '买' : '卖'}</Badge>
                              <span className="text-[10px] text-gray-400">{order.type}</span>
                            </div>
                            <button className="text-gray-400 hover:text-red-400 transition-colors"><X className="w-3 h-3" /></button>
                          </div>
                          <div className="flex justify-between text-[10px]">
                            <span className="text-gray-400">价格: <span className="text-white">${order.price.toFixed(4)}</span></span>
                            <span className="text-gray-400">数量: <span className="text-white">{order.amount}</span></span>
                          </div>
                          <div className="text-[10px] text-gray-400">已成交: {order.filled}/{order.amount}</div>
                        </div>
                      ))}
                    </ScrollArea>
                  </TabsContent>
                  <TabsContent value="history" className="h-full">
                    <div className="flex items-center justify-center h-32 text-xs text-gray-500">暂无历史记录</div>
                  </TabsContent>
                </Tabs>
              </div>
            )}
          </div>
        </div>

        {/* 弹窗 */}
        <PositionActionDialog position={positionAction.position} isOpen={!!positionAction.action} onClose={() => setPositionAction({ position: null, action: null })} action={positionAction.action} />
        {showDetail && (
          <Dialog open={showDetail} onOpenChange={setShowDetail}>
            <DialogContent className="max-w-2xl bg-slate-900 border border-white/10 text-white">
              <DialogHeader><DialogTitle className="text-white">{selectedToken.name} ({selectedToken.symbol})</DialogTitle></DialogHeader>
              <div className="space-y-4">
                <div className="grid grid-cols-4 gap-3">
                  {[{ label: '价格', value: `$${selectedToken.marketData.price.toFixed(4)}`, change: `${selectedToken.marketData.change24h > 0 ? '+' : ''}${selectedToken.marketData.change24h.toFixed(2)}%` }, { label: '市值', value: `$${formatNumber(selectedToken.marketData.marketCap)}` }, { label: '24h量', value: `$${formatNumber(selectedToken.marketData.volume24h)}` }, { label: '流通量', value: formatNumber(selectedToken.marketData.circulatingSupply) }].map((item, i) => (
                    <div key={i} className="p-3 bg-slate-800/50 rounded border border-white/10"><div className="text-xs text-gray-400">{item.label}</div><div className="text-lg font-semibold text-white">{item.value}</div>{item.change && <div className={`text-xs ${selectedToken.marketData.change24h >= 0 ? 'text-emerald-400' : 'text-red-400'}`}>{item.change}</div>}</div>
                  ))}
                </div>
                <p className="text-sm text-gray-400">{selectedToken.longDescription}</p>
              </div>
            </DialogContent>
          </Dialog>
        )}
      </div>
    </TooltipProvider>
  );
}
