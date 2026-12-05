const idrFormatter = new Intl.NumberFormat('id-ID');

/**
 * Formats an integer IDR amount as "Rp 1.234.567".
 */
export function formatIDR(amount: number): string {
  const safe = Math.trunc(amount);
  return `Rp ${idrFormatter.format(safe)}`;
}

/**
 * Formats a raw numeric input string with Indonesian thousand separators (e.g. "1000000" -> "1.000.000").
 */
export function formatDigitsWithDots(raw: string): string {
  const digits = raw.replace(/\D/g, '');
  if (digits === '') {
    return '';
  }
  const parsed = Number(digits);
  if (!Number.isSafeInteger(parsed)) {
    return idrFormatter.format(Number.MAX_SAFE_INTEGER);
  }
  return idrFormatter.format(parsed);
}

/**
 * Parses a thousand-separated numeric string back into an integer, or null if empty.
 */
export function parseFormattedInt(formatted: string): number | null {
  const digits = formatted.replace(/\D/g, '');
  if (digits === '') {
    return null;
  }
  return Number(digits);
}

/**
 * Formats an ISO timestamp into a compact relative label such as "2h ago".
 */
export function formatRelativeTime(isoDate: string | null, now: Date = new Date()): string {
  if (!isoDate) {
    return 'No movement';
  }

  const target = new Date(isoDate);
  if (Number.isNaN(target.getTime())) {
    return 'Unknown';
  }

  const diffSeconds = Math.floor((now.getTime() - target.getTime()) / 1000);
  if (diffSeconds < 60) {
    return 'Just now';
  }

  const diffMinutes = Math.floor(diffSeconds / 60);
  if (diffMinutes < 60) {
    return `${diffMinutes}m ago`;
  }

  const diffHours = Math.floor(diffMinutes / 60);
  if (diffHours < 24) {
    return `${diffHours}h ago`;
  }

  const diffDays = Math.floor(diffHours / 24);
  if (diffDays < 30) {
    return `${diffDays}d ago`;
  }

  const diffMonths = Math.floor(diffDays / 30);
  return `${diffMonths}mo ago`;
}
