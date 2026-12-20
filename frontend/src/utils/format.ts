export function formatCurrencyCents(cents: number): string {
  return new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: 'USD',
  }).format((cents || 0) / 100);
}

export function formatPercent(value: number): string {
  const pct = value <= 1 && value > 0 ? value * 100 : value;
  return `${(pct || 0).toFixed(1)}%`;
}

export function formatDateTime(iso?: string | null): string {
  if (!iso) return '—';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return d.toLocaleString(undefined, {
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  });
}

export function statusBadgeTone(
  status: string
): 'info' | 'attention' | 'success' | 'warning' | undefined {
  switch (status) {
    case 'waiting':
      return 'info';
    case 'queued':
      return 'attention';
    case 'notified':
      return 'warning';
    case 'converted':
      return 'success';
    default:
      return undefined;
  }
}
