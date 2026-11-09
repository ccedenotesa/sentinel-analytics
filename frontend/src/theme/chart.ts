export const severityColors: Record<string, string> = {
  critical: '#FF4444',
  high: '#FF8C00',
  medium: '#F5C542',
  low: '#22C55E',
  info: '#33B1E5',
};

export const severityChartColors = severityColors;

export const darkChartTheme = {
  backgroundColor: 'transparent',
  textStyle: {
    color: '#9FB0D0',
    fontFamily: 'Inter, system-ui, sans-serif',
  },
  color: ['#33B1E5', '#F5C542', '#FF8C00', '#FF4444', '#22C55E'],
  grid: {
    left: 40,
    right: 16,
    top: 24,
    bottom: 28,
    containLabel: true,
  },
  categoryAxis: {
    axisLine: { lineStyle: { color: '#1B2A4D' } },
    axisLabel: { color: '#5F6F94' },
    splitLine: { show: false },
  },
  valueAxis: {
    axisLine: { show: false },
    axisLabel: { color: '#5F6F94' },
    splitLine: { lineStyle: { color: '#1B2A4D', opacity: 0.6 } },
  },
  tooltip: {
    backgroundColor: '#0B1224',
    borderColor: '#1B2A4D',
    borderWidth: 1,
    textStyle: { color: '#FFFFFF' },
  },
  legend: {
    textStyle: { color: '#9FB0D0' },
  },
};
