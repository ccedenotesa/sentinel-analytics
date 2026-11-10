import ReactECharts from 'echarts-for-react';
import type { EChartsOption } from 'echarts';
import { darkChartTheme } from '../../theme/chart';
import type { StatsCount } from '../../types';
import { Panel } from '../Panel';

interface EventTypeDonutProps {
  counts: StatsCount[];
  total: number;
  loading: boolean;
}

const typeColors: Record<string, string> = {
  ssh: '#33B1E5',
  sudo: '#F5C542',
  su: '#FF8C00',
  firewall: '#A855F7',
  unknown: '#5F6F94',
};

export function EventTypeDonut({ counts, total, loading }: EventTypeDonutProps) {
  const data = counts.map((item) => ({
    name: (item.key || 'unknown').toUpperCase(),
    value: item.count,
    itemStyle: {
      color: typeColors[item.key] ?? typeColors.unknown,
      borderColor: '#0B1224',
      borderWidth: 2,
    },
  }));

  const option: EChartsOption = {
    ...darkChartTheme,
    animationDuration: 300,
    tooltip: {
      ...darkChartTheme.tooltip,
      trigger: 'item',
      formatter: '{b}<br/><b>{c}</b> eventos ({d}%)',
    },
    legend: {
      bottom: 0,
      left: 'center',
      itemWidth: 8,
      itemHeight: 8,
      textStyle: { color: '#9FB0D0', fontSize: 10 },
    },
    title: {
      text: total.toLocaleString('es-EC'),
      subtext: 'eventos',
      left: 'center',
      top: '34%',
      textAlign: 'center',
      textStyle: {
        color: '#FFFFFF',
        fontFamily: 'JetBrains Mono, monospace',
        fontSize: 28,
        fontWeight: 700,
      },
      subtextStyle: { color: '#9FB0D0', fontSize: 10 },
    },
    series: [
      {
        type: 'pie',
        radius: ['55%', '75%'],
        center: ['50%', '42%'],
        avoidLabelOverlap: true,
        label: { show: false },
        labelLine: { show: false },
        itemStyle: { borderColor: '#0B1224', borderWidth: 2 },
        data,
      },
    ],
  };

  return (
    <Panel
      title="Distribución por tipo"
      subtitle="Conteo exacto del rango"
      actions={<span className="font-mono text-[10px] text-ink-muted">/api/stats/summary</span>}
    >
      {loading && total === 0 ? (
        <div className="skeleton h-[260px] w-full rounded-lg" />
      ) : data.length === 0 ? (
        <div className="flex h-[260px] items-center justify-center text-center text-sm text-ink-muted">
          Sin datos en el rango
        </div>
      ) : (
        <ReactECharts option={option} notMerge lazyUpdate style={{ height: 260, width: '100%' }} />
      )}
    </Panel>
  );
}
