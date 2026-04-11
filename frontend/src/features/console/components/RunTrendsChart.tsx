import { useEffect, useRef } from 'react';
import * as echarts from 'echarts/core';
import { LineChart } from 'echarts/charts';
import { GridComponent, TooltipComponent, LegendComponent, TitleComponent } from 'echarts/components';
import { CanvasRenderer } from 'echarts/renderers';

echarts.use([LineChart, GridComponent, TooltipComponent, LegendComponent, TitleComponent, CanvasRenderer]);

export function RunTrendsChart() {
  const ref = useRef<HTMLDivElement | null>(null);

  useEffect(() => {
    if (!ref.current) return;
    const chart = echarts.init(ref.current);
    const days = Array.from({ length: 14 }, (_, i) => `${i + 1}`);
    const option = {
      grid: { left: 24, right: 16, top: 24, bottom: 24 },
      tooltip: { trigger: 'axis' },
      legend: { data: ['Workflows', 'Builds', 'Deploys'] },
      xAxis: { type: 'category', data: days, boundaryGap: false },
      yAxis: { type: 'value' },
      series: [
        { name: 'Workflows', type: 'line', smooth: true, areaStyle: {}, data: days.map(() => Math.floor(Math.random()*40)+10) },
        { name: 'Builds', type: 'line', smooth: true, areaStyle: {}, data: days.map(() => Math.floor(Math.random()*20)+5) },
        { name: 'Deploys', type: 'line', smooth: true, areaStyle: {}, data: days.map(() => Math.floor(Math.random()*12)+2) },
      ]
    } as echarts.EChartsCoreOption;
    chart.setOption(option);
    const onResize = () => chart.resize();
    window.addEventListener('resize', onResize);
    return () => { window.removeEventListener('resize', onResize); chart.dispose(); };
  }, []);

  return <div ref={ref} className="h-56 rounded border bg-white" />;
}

export default RunTrendsChart;


