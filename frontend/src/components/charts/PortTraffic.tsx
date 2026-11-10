import ReactECharts from 'echarts-for-react';
import type { EChartsOption } from 'echarts';
import { darkChartTheme } from '../../theme/chart';
import type { StatsPortTraffic } from '../../types';
import { Panel } from '../Panel';

interface PortTrafficProps {
  ports: StatsPortTraffic[];
  loading: boolean;
}

const portLabel = (p: StatsPortTraffic) => (p.port > 0 ? `${p.port}/${p.protocol}` : p.protocol);

export function PortTraffic({ ports, loading }: PortTrafficProps) {
  const option: EChartsOption = {
    ...darkChartTheme,
    animationDuration: 300,
    tooltip: {
      ...darkChartTheme.tooltip,
      trigger: 'axis',
      axisPointer: { type: 'shadow' },
      formatter: (params) => {
        const item = Array.isArray(params) ? params[0] : params;
        const p = ports[item?.dataIndex ?? -1];
        if (!p) return '';
        const ips = p.source_ips === 1 ? '1 IP de origen' : `${p.source_ips} IPs de origen`;
        return `${portLabel(p)}<br/><b>${p.count}</b> conexiones bloqueadas<br/>${ips}`;
      },
    },
    grid: { top: 8, right: 16, bottom: 28, left: 44, containLabel: false },
    xAxis: {
      type: 'category',
      data: ports.map(portLabel),
      axisLine: { lineStyle: { color: '#1B2A4D' } },
      axisTick: { show: false },
      axisLabel: {
        color: '#9FB0D0',
        fontFamily: 'JetBrains Mono, monospace',
        fontSize: 10,
        interval: 0,
        rotate: ports.length > 10 ? 35 : 0,
      },
    },
    yAxis: {
      type: 'value',
      minInterval: 1,
      axisLine: { show: false },
      axisTick: { show: false },
      axisLabel: { color: '#5F6F94', fontSize: 10 },
      splitLine: { lineStyle: { color: '#1B2A4D', opacity: 0.6 } },
    },
    series: [
      {
        type: 'bar',
        data: ports.map((p) => p.count),
        barMaxWidth: 28,
        itemStyle: { color: '#A855F7', borderRadius: [4, 4, 0, 0] },
      },
    ],
  };

  return (
    <Panel
      title="Tráfico bloqueado por puerto"
      subtitle="Conexiones rechazadas por el firewall (UFW) de los servidores monitoreados"
      actions={<span className="font-mono text-[10px] text-ink-muted">/api/stats/port-traffic</span>}
    >
      {loading && ports.length === 0 ? (
        <div className="skeleton h-[240px] w-full rounded-lg" />
      ) : ports.length === 0 ? (
        <div className="flex h-[240px] items-center justify-center text-center text-sm text-ink-muted">
          Sin conexiones bloqueadas en el rango
        </div>
      ) : (
        <ReactECharts option={option} notMerge lazyUpdate style={{ height: 240, width: '100%' }} />
      )}
    </Panel>
  );
}
