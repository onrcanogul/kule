import { expect, test } from 'vitest';
import { en } from './en';
import { searchable, setLanguage, t } from './index';
import { tr } from './tr';

const params = (text: string) => (text.match(/\{\w+\}/g) ?? []).sort();

test('both languages take the same parameters', () => {
  for (const key of Object.keys(en) as (keyof typeof en)[]) expect(params(tr[key]), key).toEqual(params(en[key]));
});

test('search ignores case in either language', () => {
  for (const language of ['en', 'tr'] as const) {
    setLanguage(language);
    expect(searchable('INVOICE')).toBe(searchable('invoice'));
    expect(searchable('İZİN')).toBe(searchable('izin'));
  }
  expect(t('status.done')).toBe('bitti');
  setLanguage('en');
  expect(t('status.done')).toBe('done');
});
