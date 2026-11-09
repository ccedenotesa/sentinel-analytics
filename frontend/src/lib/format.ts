export function formatTime(ts: string): string {
  const d = new Date(ts);
  if (isNaN(d.getTime())) return ts;
  return d.toLocaleTimeString('es-EC', {
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
    hour12: false,
  });
}

export function formatDate(ts: string): string {
  const d = new Date(ts);
  if (isNaN(d.getTime())) return '';
  return d.toLocaleDateString('es-EC', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
  });
}

export function formatDateTime(ts: string): string {
  const date = formatDate(ts);
  const time = formatTime(ts);
  return date ? `${date} ${time}` : time;
}

export function formatTimelineLabel(date: Date, range: string): string {
  const pad = (value: number) => String(value).padStart(2, '0');
  const time = `${pad(date.getHours())}:${pad(date.getMinutes())}`;
  if (range === '7d') {
    return `${pad(date.getDate())}/${pad(date.getMonth() + 1)} ${time}`;
  }
  return time;
}
