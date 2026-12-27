import type { ReactNode, RefObject } from 'react';
import { t } from '../i18n';
import { planLook } from '../lib/plan';
import type { View } from '../store';
import type { PlanSnapshot } from '../types/snapshot';
import { Button, Dot } from './primitives';

const VIEWS: View[] = ['sessions', 'plan'];

export function TopBar({ snapshot, query, onSearch, searchRef, project, view, onView, onSetup, onDraft }: {
  snapshot: PlanSnapshot;
  query: string;
  onSearch: (query: string) => void;
  searchRef: RefObject<HTMLInputElement | null>;
  project: ReactNode;
  view: View;
  onView: (view: View) => void;
  onSetup: () => void;
  onDraft?: () => void; // missing when no plan can be written now
}) {
  const online = snapshot.collector.online;
  return (
    <header className="top">
      <span className="brand">{t('app.name')}</span>
      <span className="dim">/</span>
      {project}
      <nav className="tabs" aria-label={t('top.views')}>
        {VIEWS.map((v) => <button key={v} type="button" className="tab" aria-current={v === view ? 'page' : undefined} onClick={() => onView(v)}>{t(`view.${v}`)}</button>)}
      </nav>
      {onDraft && <Button onClick={onDraft}>{t('draft.new')}</Button>}
      <input
        ref={searchRef}
        className="search"
        aria-label={t('top.searchLabel')}
        placeholder={t(view === 'plan' ? 'top.search' : 'top.searchSessions')}
        value={query}
        onChange={(e) => onSearch(e.target.value)}
      />
      <button type="button" className="top-link" title={t('setup.title')} onClick={onSetup}>
        <span className="dot" style={{ color: online ? 'var(--ok)' : 'var(--fail)' }} aria-hidden="true" />
        {t(online ? 'top.online' : 'top.offline')}
      </button>
    </header>
  );
}

export function PlanState({ snapshot }: { snapshot: PlanSnapshot }) {
  const { color, label } = planLook(snapshot.plan);
  return <Dot color={color}>{t(label)}</Dot>;
}
