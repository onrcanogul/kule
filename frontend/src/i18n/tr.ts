export const tr = {
  'app.name': 'kule',
} as const;

export type TextKey = keyof typeof tr;

export function t(key: TextKey): string {
  return tr[key];
}
