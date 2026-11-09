import { useMemo } from 'react';
import ReactECharts from 'echarts-for-react';
import type { EChartsOption } from 'echarts';
import { darkChartTheme } from '../../theme/chart';
import type { SecurityEvent } from '../../types';
import { formatTimelineLabel } from '../../lib/format';
import { Panel } from '../Panel';

interface EventsTimelineProps {
  events: SecurityEvent[];
  range: string;
  rangeLabel: string;
  loading: boolean;
}

interface TimelineBucket {
  time: number;
  label: string;
  total: number;
  critical: number;
}

export function EventsTimeline({ events, range, rangeLabel, loading }: EventsTimelineProps) {
  const buckets = useMemo(() => {
    const map = new Map<string, TimelineBucket>();

    events.forEach((event) => {
      const date = new Date(event.timestamp);
      if (isNaN(date.getTime())) return;

      const key = `${date.getFullYear()}-${date.getMonth()}-${date.getDate()}-${date.getHours()}-${date.getMinutes()}`;
      const bucket = map.get(key) ?? {
        time: date.getTime(),
        label: formatTimelineLabel(date, range),
        total: 0,
        critical: 0,
      };

      bucket.total += 1;
      if (event.severity === 'critical') bucket.critical += 1;
      map.set(key, bucket);
    });

    return [...map.values()].sort((a, b) => a.time - b.time);
  }, [events, range]);

  const hasData = buckets.length > 0;

  const option: EChartsOption = {
    ...darkChartTheme,
    animationDuration: 300,
    tooltip: {
      ...darkChartTheme.tooltip,
      trigger: 'axis',
      axisPointer: { type: 'line', lineStyle: { color: '#1B2A4D' } },
    },
    legend: {
      data: ['Eventos', 'Críticos'],
      top: 0,
      right: 0,
      itemWidth: 10,
      itemHeight: 6,
      textStyle: { color: '#9FB0D0', fontSize: 10 },
    },
    grid: { top: 34, right: 12, bottom: 26, left: 36, containLabel: true },
    xAxis: {
      type: 'category',
      data: buckets.map((bucket) => bucket.label),
      boundaryGap: false,
      axisLine: { lineStyle: { color: '#1B2A4D' } },
      axisTick: { show: false },
      axisLabel: { color: '#5F6F94', fontSize: 10, hideOverlap: true },
    },
    yAxis: {
      type: 'value',
      minInterval: 1,
      axisLine: { show: false },
      axisLabel: { color: '#5F6F94', fontSize: 10 },
      splitLine: { lineStyle: { color: '#1B2A4D', opacity: 0.6 } },
    },
    series: [
      {
        name: 'Eventos',
        type: 'line',
        smooth: true,
        symbol: 'circle',
        symbolSize: 4,
        data: buckets.map((bucket) => bucket.total),
        lineStyle: { color: '#33B1E5', width: 2 },
        itemStyle: { color: '#33B1E5' },
        areaStyle: {
          color: {
            type: 'linear',
            x: 0,
            y: 0,
            x2: 0,
            y2: 1,
            colorStops: [
              { offset: 0, color: 'rgba(51, 177, 229, 0.35)' },
              { offset: 1, color: 'rgba(51, 177, 229, 0)' },
            ],
          },
        },
      },
      {
        name: 'Críticos',
        type: 'line',
        smooth: true,
        symbol: 'circle',
        symbolSize: 4,
        data: buckets.map((bucket) => bucket.critical),
        lineStyle: { color: '#FF4444', width: 1.5 },
        itemStyle: { color: '#FF4444' },
        areaStyle: { color: 'rgba(255, 68, 68, 0.10)' },
      },
    ],
  };

  return (
    <Panel
      title="Eventos en el tiempo"
      subtitle={`${rangeLabel} · hora local`}
      actions={<span className="font-mono text-[10px] text-ink-muted">muestra 250 · 10 s</span>}
    >
      {loading && !hasData ? (
        <div className="skeleton h-[280px] w-full rounded-lg" />
      ) : !hasData ? (
        <div className="flex h-[280px] items-center justify-center text-center text-sm text-ink-muted">
          Sin eventos en el rango seleccionado
        </div>
      ) : (
        <ReactECharts
          option={option}
          notMerge
          lazyUpdate
          style={{ height: 280, width: '100%' }}
        />
      )}
    </Panel>
  );
}
