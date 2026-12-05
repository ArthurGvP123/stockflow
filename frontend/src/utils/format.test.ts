import { describe, expect, it } from 'vitest';
import {
  formatDigitsWithDots,
  formatIDR,
  formatRelativeTime,
  parseFormattedInt,
} from './format';

describe('formatIDR', () => {
  it('formats integer IDR values with Indonesian thousand separators', () => {
    expect(formatIDR(0)).toBe('Rp 0');
    expect(formatIDR(15000)).toBe('Rp 15.000');
    expect(formatIDR(1234567)).toBe('Rp 1.234.567');
  });

  it('truncates decimals if passed a non-integer', () => {
    expect(formatIDR(15000.89)).toBe('Rp 15.000');
  });
});

describe('formatDigitsWithDots & parseFormattedInt', () => {
  it('formats raw numeric strings into dot-separated thousands', () => {
    expect(formatDigitsWithDots('')).toBe('');
    expect(formatDigitsWithDots('1000000')).toBe('1.000.000');
    expect(formatDigitsWithDots('Rp 25.000abc')).toBe('25.000');
  });

  it('parses formatted strings back to integers or null when empty', () => {
    expect(parseFormattedInt('')).toBeNull();
    expect(parseFormattedInt('1.000.000')).toBe(1000000);
    expect(parseFormattedInt('0')).toBe(0);
  });
});

describe('formatRelativeTime', () => {
  const fixedNow = new Date('2026-12-05T12:00:00Z');

  it('handles null and invalid timestamps safely', () => {
    expect(formatRelativeTime(null, fixedNow)).toBe('No movement');
    expect(formatRelativeTime('not-a-date', fixedNow)).toBe('Unknown');
  });

  it('formats seconds, minutes, hours, and days', () => {
    expect(formatRelativeTime('2026-12-05T11:59:30Z', fixedNow)).toBe('Just now');
    expect(formatRelativeTime('2026-12-05T11:55:00Z', fixedNow)).toBe('5m ago');
    expect(formatRelativeTime('2026-12-05T10:00:00Z', fixedNow)).toBe('2h ago');
    expect(formatRelativeTime('2026-12-02T12:00:00Z', fixedNow)).toBe('3d ago');
  });
});
