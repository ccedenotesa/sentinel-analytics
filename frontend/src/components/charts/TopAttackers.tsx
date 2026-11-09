import ReactECharts from 'echarts-for-react';
import type { EChartsOption } from 'echarts';
import { darkChartTheme } from '../../theme/chart';
import type { StatsFailedByIP } from '../../types';
import { Panel } from '../Panel';

interface TopAttackersProps {
  stats: StatsFailedByIP[];
  loading: boolean;
}

export function TopAttackers({ stats, loading }: TopAttackersProps) {
  const option: EChartsOption = {
    ...darkChartTheme,
    animationDuration: 300,
    tooltip: {
      ...darkChartTheme.tooltip,
      trigger: 'axis',
      axisPointer: { type: 'shadow' },
      formatter: (params) => {
        const item = Array.isArray(params) ? params[0] : params;
        const value = typeof item?.value === 'number' ? item.value : Number(item?.value ?? 0);
        return `${item?.name ?? ''}<br/><b>${value}</b> intentos fallidos`;
      },
    },
    grid: { top: 4, right: 28, bottom: 4, left: 146, containLabel: false },
    xAxis: {
      type: 'value',
      minInterval: 1,
      axisLine: { show: false },
      axisTick: { show: false },
      axisLabel: { color: '#5F6F94', fontSize: 10 },
      splitLine: { lineStyle: { color: '#1B2A4D', opacity: 0.6 } },
    },
    yAxis: {
      type: 'category',
      inverse: true,
      data: stats.map((stat) => stat.ip_origin),
      axisLine: { show: false },
      axisTick: { show: false },
      axisLabel: {
        width: 138,
        overflow: 'truncate',
        formatter: (_value: string, index: number) => {
          const stat = stats[index];
          if (!stat) return '';
          const country =
            stat.country === 'local'
              ? 'Red local'
              : stat.country && stat.country !== 'unknown'
                ? stat.country
                : 'Desconocido';
          return `{ip|${stat.ip_origin}}\n{country|${country}}`;
        },
        rich: {
          ip: { color: '#FFFFFF', fontFamily: 'JetBrains Mono, monospace', fontSize: 11 },
          country: { color: '#9FB0D0', fontSize: 10, lineHeight: 16 },
        },
      },
    },
    series: [
      {
        type: 'bar',
        data: stats.map((stat, index) => ({
          value: stat.count,
          itemStyle: {
            color: index === 0 ? '#FF4444' : index < 4 ? '#FF8C00' : '#F5C542',
            borderRadius: [0, 4, 4, 0],
          },
        })),
        barWidth: 14,
        label: {
          show: true,
          position: 'right',
          color: '#9FB0D0',
          fontFamily: 'JetBrains Mono, monospace',
          fontSize: 10,
        },
      },
    ],
  };

  return (
    <Panel
      title="Top IPs atacantes"
      subtitle="Intentos fallidos agrupados por origen"
      actions={<span className="font-mono text-[10px] text-ink-muted">/api/stats/failed-by-ip</span>}
    >
      {loading && stats.length === 0 ? (
        <div className="skeleton h-[260px] w-full rounded-lg" />
      ) : stats.length === 0 ? (
        <div className="flex h-[260px] items-center justify-center text-center text-sm text-ink-muted">
          Sin intentos fallidos en el rango
        </div>
      ) : (
        <ReactECharts option={option} notMerge lazyUpdate style={{ height: 260, width: '100%' }} />
      )}
    </Panel>
  );
}
