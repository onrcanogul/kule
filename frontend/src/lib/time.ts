import { t } from '../i18n/tr';

const MINUTE = 60_000;

// clock renders local wall time, naming the day when it is not today.
export function clock(iso: string, now: Date): string {
  const at = new Date(iso);
  const hhmm = `${String(at.getHours()).padStart(2, '0')}:${String(at.getMinutes()).padStart(2, '0')}`;
  const days = Math.round((startOfDay(now) - startOfDay(at)) / (24 * 60 * MINUTE));
  if (days <= 0) return hhmm;
  if (days === 1) return t('time.yesterday', { clock: hhmm });
  return `${String(at.getDate()).padStart(2, '0')}.${String(at.getMonth() + 1).padStart(2, '0')} ${hhmm}`;
}

function startOfDay(d: Date): number {
  return new Date(d.getFullYear(), d.getMonth(), d.getDate()).getTime();
}

// duration renders the time elapsed between since and now.
export function duration(since: string, now: Date): string {
  const minutes = Math.floor((now.getTime() - new Date(since).getTime()) / MINUTE);
  if (minutes < 1) return t('time.now');
  if (minutes < 60) return t('time.minutes', { m: minutes });
  const h = Math.floor(minutes / 60);
  if (h >= 24) return t('time.days', { d: Math.floor(h / 24) });
  const m = minutes % 60;
  return m === 0 ? t('time.hours', { h }) : t('time.hoursMinutes', { h, m });
}
