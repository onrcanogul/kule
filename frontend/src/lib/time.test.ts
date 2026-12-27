import { expect, test } from 'vitest';
import { clock, duration } from './time';

const now = new Date('2026-12-27T14:04:00+03:00');
const ago = (seconds: number) => new Date(now.getTime() - seconds * 1000).toISOString();

test.each([
  [59, 'now'], [60, '1 min'], [59 * 60 + 59, '59 min'], [60 * 60, '1 h'], [72 * 60, '1 h 12 min'],
  [24 * 3600 - 1, '23 h 59 min'], [24 * 3600, '1 d'], [-30, 'now'],
])('%d seconds is "%s"', (seconds, want) => expect(duration(ago(seconds), now)).toBe(want));

test.each([
  ['2026-12-27T13:20:00+03:00', '13:20'],
  ['2026-12-27T00:00:00+03:00', '00:00'],
  ['2026-12-26T23:59:00+03:00', 'yesterday 23:59'],
  ['2026-12-24T09:05:00+03:00', '24.12 09:05'],
])('%s is "%s"', (at, want) => expect(clock(at, now)).toBe(want));
