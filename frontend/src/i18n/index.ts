import { en } from './en';
import { tr } from './tr';

export type TextKey = keyof typeof en;
export type Params = Record<string, string | number>;

const LANGUAGES = { en, tr };
export type Language = keyof typeof LANGUAGES;
export const languages = Object.keys(LANGUAGES) as Language[];

let current: Language = 'en';

// setLanguage switches every later t(). The backend decides which one it is.
export function setLanguage(language: Language) {
  current = language;
  document.documentElement.lang = language;
}

export function t(key: TextKey, params?: Params): string {
  const text: string = LANGUAGES[current][key];
  return params ? text.replace(/\{(\w+)\}/g, (all, name: string) => String(params[name] ?? all)) : text;
}

export function hasText(key: string): key is TextKey {
  return key in en;
}

// searchable folds case by the rules of the language, so that I finds both i
// and, in Turkish, ı.
export function searchable(text: string): string {
  return text.toLocaleLowerCase(current).replaceAll('ı', 'i').replaceAll('i\u0307', 'i');
}
