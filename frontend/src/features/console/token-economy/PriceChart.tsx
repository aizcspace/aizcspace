import { useEffect, useRef } from 'react';
import { BarChart3 } from 'lucide-react';

// 价格数据点接口
interface PriceDataPoint {
  timestamp: number;
  price: number;
  volume?: number;
}

// 图表配置接口
interface ChartConfig {
  width: number;
  height: number;
  padding: number;
  gridLines: {
    horizontal: number;
    vertical: number;
  };
  colors: {
    background: string;
    grid: string;
    line: string;
    point: string;
    text: string;
    high: string;
    low: string;
  };
}

interface PriceChartProps {
  pair: string;
  data?: PriceDataPoint[];
  className?: string;
  config?: Partial<ChartConfig>;
}

export function PriceChart({ pair, data, className = '', config }: PriceChartProps) {
  const canvasRef = useRef<HTMLCanvasElement>(null);

  // 默认配置
  const defaultConfig: ChartConfig = {
    width: 0,
    height: 0,
    padding: 20,
    gridLines: {
      horizontal: 5,
      vertical: 10,
    },
    colors: {
      background: '#f8fafc',
      grid: '#e2e8f0',
      line: '#3b82f6',
      point: '#3b82f6',
      text: '#64748b',
      high: '#059669',
      low: '#dc2626',
    },
  };

  const chartConfig = { ...defaultConfig, ...config };

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;

    const ctx = canvas.getContext('2d');
    if (!ctx) return;

    // 清空画布
    ctx.clearRect(0, 0, canvas.width, canvas.height);

    // 设置画布尺寸
    const rect = canvas.getBoundingClientRect();
    canvas.width = rect.width * window.devicePixelRatio;
    canvas.height = rect.height * window.devicePixelRatio;
    ctx.scale(window.devicePixelRatio, window.devicePixelRatio);

    // 绘制价格图表
    const width = rect.width;
    const height = rect.height;
    const padding = chartConfig.padding;

    // 背景
    ctx.fillStyle = chartConfig.colors.background;
    ctx.fillRect(0, 0, width, height);

    // 网格线
    ctx.strokeStyle = chartConfig.colors.grid;
    ctx.lineWidth = 1;
    
    // 水平网格线
    for (let i = 0; i <= chartConfig.gridLines.horizontal; i++) {
      const y = padding + (height - 2 * padding) * (i / chartConfig.gridLines.horizontal);
      ctx.beginPath();
      ctx.moveTo(padding, y);
      ctx.lineTo(width - padding, y);
      ctx.stroke();
    }

    // 垂直网格线
    for (let i = 0; i <= chartConfig.gridLines.vertical; i++) {
      const x = padding + (width - 2 * padding) * (i / chartConfig.gridLines.vertical);
      ctx.beginPath();
      ctx.moveTo(x, padding);
      ctx.lineTo(x, height - padding);
      ctx.stroke();
    }

    // 处理价格数据
    const priceData = data && data.length > 0 
      ? data.map(point => point.price)
      : Array.from({ length: 50 }, (_, i) => {
          const basePrice = 0.25;
          const variation = Math.sin(i * 0.2) * 0.02 + Math.random() * 0.01;
          return basePrice + variation;
        });

    // 绘制价格线
    ctx.strokeStyle = chartConfig.colors.line;
    ctx.lineWidth = 2;
    ctx.beginPath();

    priceData.forEach((price, index) => {
      const x = padding + (width - 2 * padding) * (index / (priceData.length - 1));
      const y = height - padding - (height - 2 * padding) * ((price - Math.min(...priceData)) / (Math.max(...priceData) - Math.min(...priceData)));
      
      if (index === 0) {
        ctx.moveTo(x, y);
      } else {
        ctx.lineTo(x, y);
      }
    });

    ctx.stroke();

    // 绘制价格点
    ctx.fillStyle = chartConfig.colors.point;
    priceData.forEach((price, index) => {
      const x = padding + (width - 2 * padding) * (index / (priceData.length - 1));
      const y = height - padding - (height - 2 * padding) * ((price - Math.min(...priceData)) / (Math.max(...priceData) - Math.min(...priceData)));
      
      ctx.beginPath();
      ctx.arc(x, y, 3, 0, 2 * Math.PI);
      ctx.fill();
    });

    // 添加标签
    ctx.fillStyle = chartConfig.colors.text;
    ctx.font = '12px Inter, sans-serif';
    ctx.textAlign = 'center';
    ctx.fillText(`${pair} Price Chart`, width / 2, 20);

    // 价格标签
    const minPrice = Math.min(...priceData);
    const maxPrice = Math.max(...priceData);
    ctx.textAlign = 'right';
    ctx.fillStyle = chartConfig.colors.high;
    ctx.fillText(`$${maxPrice.toFixed(4)}`, width - padding, padding + 15);
    ctx.fillStyle = chartConfig.colors.low;
    ctx.fillText(`$${minPrice.toFixed(4)}`, width - padding, height - padding + 15);

  }, [pair, data]);

  return (
    <div className={`relative ${className}`}>
      <canvas
        ref={canvasRef}
        className="w-full h-full"
        style={{ width: '100%', height: '100%' }}
      />
      <div className="absolute inset-0 flex items-center justify-center pointer-events-none">
        <div className="text-center text-gray-500 opacity-50">
          <BarChart3 className="w-8 h-8 mx-auto mb-2" />
          <p className="text-sm">{pair} 实时图表</p>
        </div>
      </div>
    </div>
  );
}
