import ReactECharts from 'echarts-for-react';
import type { EChartsOption } from 'echarts';
import { darkChartTheme } from '../../theme/chart';
import type { StatsHeatmapCell } from '../../types';
import { Panel } from '../Panel';

interface OffHoursHeatmapProps {
  heatmap: StatsHeatmapCell[];
  loading: boolean;
}

const weekdays = ['Lun', 'Mar', 'Mié', 'Jue', 'Vie', 'Sáb', 'Dom'];
const weekdayOrder = [1, 2, 3, 4, 5, 6, 0];
const weekdayIndex = new Map(weekdayOrder.map((weekday, index) => [weekday, index]));
const hours = Array.from({ length: 24 }, (_, hour) => String(hour));

export function OffHoursHeatmap({ heatmap, loading }: OffHoursHeatmapProps) {
  const total = heatmap.reduce((sum, cell) => sum + cell.count, 0);
  const max = Math.max(1, ...heatmap.map((cell) => cell.count));
  const hasData = heatmap.length > 0 && total > 0;

  const option: EChartsOption = {
    ...darkChartTheme,
    animationDuration: 300,
    tooltip: {
      ...darkChartTheme.tooltip,
      position: 'top',
      formatter: (params) => {
        const value = (params as { value?: [number, number, number] }).value;
        if (!value) return '';
        const [hour, weekdayIndexValue, count] = value;
        const day = weekdays[weekdayIndexValue] ?? String(weekdayIndexValue);
        return `${day} ${String(hour).padStart(2, '0')}:00 — ${count} evento${count === 1 ? '' : 's'}`;
      },
    },
    grid: { top: 8, right: 8, bottom: 48, left: 36, containLabel: true },
    xAxis: {
      type: 'category',
      data: hours,
      axisLine: { lineStyle: { color: '#1B2A4D' } },
      axisTick: { show: false },
      axisLabel: {
        color: '#5F6F94',
        fontSize: 9,
        formatter: (value: string) => (Number(value) % 3 === 0 ? `${value}h` : ''),
      },
    },
    yAxis: {
      type: 'category',
      data: weekdays,
      axisLine: { show: false },
      axisTick: { show: false },
      axisLabel: { color: '#9FB0D0', fontSize: 10 },
    },
    visualMap: {
      min: 0,
      max,
      calculable: false,
      orient: 'horizontal',
      left: 'center',
      bottom: 0,
      itemWidth: 100,
      itemHeight: 8,
      textStyle: { color: '#5F6F94', fontSize: 9 },
      inRange: {
        color: ['#0F1A33', '#1B2A4D', '#33B1E5', '#F5C542', '#FF4444'],
      },
    },
    series: [
      {
        type: 'heatmap',
        data: heatmap.map((cell) => [
          cell.hour,
          weekdayIndex.get(cell.weekday) ?? cell.weekday,
          cell.count,
        ]),
        itemStyle: { borderColor: '#0B1224', borderWidth: 1, borderRadius: 2 },
        emphasis: {
          itemStyle: { borderColor: '#FFFFFF', borderWidth: 1 },
        },
        markArea: {
          silent: true,
          itemStyle: { color: 'rgba(95, 111, 148, 0.10)' },
          data: [
            [{ xAxis: 0 }, { xAxis: 8 }],
            [{ xAxis: 18 }, { xAxis: 23 }],
            [{ yAxis: 'Sáb' }, { yAxis: 'Dom' }],
          ],
        },
      },
    ],
  };

  return (
    <Panel
      title="Heatmap hora × día"
      subtitle="Franja sombreada: fuera de horario 08:00–18:00 y fines de semana"
      actions={<span className="font-mono text-[10px] text-ink-muted">60 s</span>}
    >
      {loading && !hasData ? (
        <div className="skeleton h-[260px] w-full rounded-lg" />
      ) : !hasData ? (
        <div className="flex h-[260px] items-center justify-center text-center text-sm text-ink-muted">
          Sin eventos en el rango seleccionado
        </div>
      ) : (
        <ReactECharts option={option} notMerge lazyUpdate style={{ height: 260, width: '100%' }} />
      )}
    </Panel>
  );
}
