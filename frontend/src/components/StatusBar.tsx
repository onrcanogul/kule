import { languages, t } from '../i18n';
import { needsUser, proposals } from '../lib/sessions';
import { counts } from '../lib/tasks';
import { viewOf, type Store, type UiState } from '../store';
import type { PlanSnapshot } from '../types/snapshot';
import { Kbd } from './primitives';

export function StatusBar({ snapshot, store, ui }: { snapshot: PlanSnapshot; store: Store; ui: UiState }) {
  const c = counts(snapshot);
  const plan = viewOf(ui) === 'plan';
  const current = snapshot.unmatchedSessions.filter((x) => x.current);
  const parts: { n: number; label: string; color?: string }[] = !plan ? [
    { n: current.length, label: t('bar.sessions'), color: 'var(--text)' },
    { n: current.filter(needsUser).length + proposals(snapshot).length, label: t('bar.asking'), color: 'var(--accent)' },
  ] : [
    { n: c.total, label: t('bar.total'), color: 'var(--text)' },
    { n: c.done, label: t('bar.done'), color: 'var(--ok)' },
    { n: c.attention, label: t('bar.attention'), color: 'var(--accent)' },
    { n: c.running, label: t('bar.running'), color: 'var(--run)' },
    { n: c.waiting, label: t('bar.waiting') },
  ];
  return (
    <footer className="bar">
      {ui.error || ui.notice ? (
        <span role="alert" className="bar-message" data-error={!!ui.error}>{ui.error ?? ui.notice}</span>
      ) : (
        <span>
          {parts.map((p, i) => (
            <span key={p.label}>{i > 0 && ' · '}<span style={{ color: p.color }}>{p.n}</span> {p.label}</span>
          ))}
        </span>
      )}
      <span className="bar-keys">
        <span className="bar-languages" role="group" aria-label={t('bar.language')}>
          {languages.map((l) => <button key={l} type="button" lang={l} aria-pressed={l === snapshot.language} onClick={() => l !== snapshot.language && void store.run(store.backend.setLanguage(l))}>{l}</button>)}
        </span>
        <span><Kbd>j</Kbd> <Kbd>k</Kbd> {t('bar.move')}</span>
        <span><Kbd>{t('key.enter')}</Kbd> {t('bar.open')}</span>
        {plan && <span><Kbd>{t('key.space')}</Kbd> {t('bar.pause')}</span>}
        <span><Kbd>?</Kbd> {t('bar.help')}</span>
      </span>
    </footer>
  );
}
