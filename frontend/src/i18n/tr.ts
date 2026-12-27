// Every UI string lives here, grouped by section. {name} marks a parameter.
// A second language only needs another file with the same keys.
export const tr = {
  'app.name': 'kule',

  // status
  'status.done': 'bitti',
  'status.running': 'çalışıyor',
  'status.verifying': 'kontrol ediliyor',
  'status.permission': 'izin bekliyor',
  'status.waiting': 'cevap bekliyor',
  'status.review': 'kontrol sende',
  'status.failed': 'kontrol kaldı',
  'status.ready': 'hazır',
  'status.launching': 'başlatılıyor',
  'status.queued': 'yuva bekliyor',
  'status.blocked': 'sırada',
  'status.stale': '{status} · {duration} sessiz',

  // agents
  'agent.claude': 'claude code',
  'agent.codex': 'codex',

  // time
  'time.now': 'şimdi',
  'time.minutes': '{m} dk',
  'time.hours': '{h} sa',
  'time.hoursMinutes': '{h} sa {m} dk',
  'time.days': '{d} gün',
  'time.yesterday': 'dün {clock}',

  // primitives
  'stepper.before': 'aynı anda',
  'stepper.after': 'agent',
  'stepper.less': 'paralel agent sayısını azalt',
  'stepper.more': 'paralel agent sayısını artır',

  // gallery
  'gallery.markers': 'işaretler',
  'gallery.controls': 'kontroller',
  'gallery.screens': 'ekranlar',
} as const;

export type TextKey = keyof typeof tr;
export type Params = Record<string, string | number>;

export function t(key: TextKey, params?: Params): string {
  const text: string = tr[key];
  return params ? text.replace(/\{(\w+)\}/g, (all, name: string) => String(params[name] ?? all)) : text;
}
